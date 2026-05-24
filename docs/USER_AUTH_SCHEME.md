# BToms 用户认证与权限体系方案

## 一、概述

本文档定义 BToms 平台的用户认证、授权、权限管理、积分系统、多租户隔离的完整技术方案。

## 二、技术选型

| 组件 | 方案 | 理由 |
|------|------|------|
| 认证方式 | JWT (RS256) + Refresh Token | 无状态、可扩展、支持微服务 |
| 密码存储 | bcrypt (cost=12) | 行业标准、抗彩虹表 |
| 会话管理 | Redis (Refresh Token 黑名单) | 支持主动注销 |
| API 网关鉴权 | Kitex Middleware | 统一入口、无侵入 |
| OAuth2 | Google / GitHub / 飞书 | 降低注册门槛 |

## 三、数据库设计

### 3.1 users 表

```sql
CREATE TABLE users (
    id            BIGINT AUTO_INCREMENT PRIMARY KEY,
    user_id       VARCHAR(36)  NOT NULL UNIQUE,        -- UUID
    email         VARCHAR(255) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL DEFAULT '',     -- bcrypt, 空串表示 OAuth 用户
    display_name  VARCHAR(100) NOT NULL DEFAULT '',
    avatar_url    VARCHAR(512),
    oauth_provider VARCHAR(32),                          -- 'google' | 'github' | 'feishu'
    oauth_id      VARCHAR(255),                          -- 第三方用户 ID
    role          VARCHAR(16)  NOT NULL DEFAULT 'user',  -- 'admin' | 'user' | 'viewer'
    status        TINYINT      NOT NULL DEFAULT 1,       -- 1=active, 0=disabled
    credits       INT          NOT NULL DEFAULT 100,     -- 积分余额
    created_at    BIGINT       NOT NULL,
    updated_at    BIGINT       NOT NULL,
    last_login_at BIGINT,

    UNIQUE INDEX idx_oauth (oauth_provider, oauth_id),
    INDEX idx_email (email)
);
```

### 3.2 refresh_tokens 表

```sql
CREATE TABLE refresh_tokens (
    id           BIGINT AUTO_INCREMENT PRIMARY KEY,
    token_hash   VARCHAR(128) NOT NULL UNIQUE,    -- SHA-256(token)
    user_id      VARCHAR(36)  NOT NULL,
    device_info  VARCHAR(256),                     -- User-Agent 摘要
    expires_at   BIGINT       NOT NULL,
    created_at   BIGINT       NOT NULL,
    revoked      TINYINT      NOT NULL DEFAULT 0,

    INDEX idx_user (user_id),
    FOREIGN KEY (user_id) REFERENCES users(user_id) ON DELETE CASCADE
);
```

### 3.3 credit_transactions 表

```sql
CREATE TABLE credit_transactions (
    id               BIGINT AUTO_INCREMENT PRIMARY KEY,
    trx_id           VARCHAR(36)  NOT NULL UNIQUE,   -- UUID
    user_id          VARCHAR(36)  NOT NULL,
    delta            INT          NOT NULL,           -- 正=充值/补偿，负=消耗
    balance_after    INT          NOT NULL,           -- 变动后余额
    reason           VARCHAR(64)  NOT NULL,           -- 'project_create' | 'admin_grant' | 'daily_login'
    related_project  VARCHAR(36),                     -- 关联项目 ID
    metadata         JSON,                            -- 扩展字段
    created_at       BIGINT       NOT NULL,

    INDEX idx_user_time (user_id, created_at),
    FOREIGN KEY (user_id) REFERENCES users(user_id) ON DELETE CASCADE
);
```

### 3.4 现有表改造

```sql
-- projects 表添加 owner_id 外键
ALTER TABLE projects ADD COLUMN owner_id VARCHAR(36);
ALTER TABLE projects ADD INDEX idx_owner (owner_id);
ALTER TABLE projects ADD FOREIGN KEY (owner_id) REFERENCES users(user_id);
```

## 四、API 设计

### 4.1 注册

```
POST /api/auth/register
Content-Type: application/json

Request:
{
    "email": "user@example.com",
    "password": "SecurePass123!",
    "display_name": "张三"
}

Response 201:
{
    "user_id": "uuid",
    "email": "user@example.com",
    "display_name": "张三",
    "access_token": "eyJ...",
    "refresh_token": "rt_...",
    "expires_in": 3600
}

Error 409: {"code": "EMAIL_EXISTS", "message": "邮箱已被注册"}
```

### 4.2 登录

```
POST /api/auth/login
Content-Type: application/json

Request:
{
    "email": "user@example.com",
    "password": "SecurePass123!"
}

Response 200:
{
    "user_id": "uuid",
    "access_token": "eyJ...",
    "refresh_token": "rt_...",
    "expires_in": 3600
}

Error 401: {"code": "INVALID_CREDENTIALS", "message": "邮箱或密码错误"}
Error 403: {"code": "ACCOUNT_DISABLED", "message": "账户已被禁用"}
```

### 4.3 刷新 Token

```
POST /api/auth/refresh
Content-Type: application/json

Request:
{
    "refresh_token": "rt_..."
}

Response 200:
{
    "access_token": "eyJ...",
    "refresh_token": "rt_new_...",
    "expires_in": 3600
}

Error 401: {"code": "TOKEN_EXPIRED", "message": "Refresh Token 已过期"}
```

### 4.4 注销

```
POST /api/auth/logout
Authorization: Bearer <access_token>

Response 204: No Content
```

### 4.5 OAuth2 跳转

```
GET /api/auth/oauth/{provider}
Query: redirect_uri=https://btoms.com/callback

302 → Google/GitHub/飞书授权页
```

### 4.6 OAuth2 回调

```
GET /api/auth/oauth/{provider}/callback
Query: code=xxx&state=yyy

Response 302 → 前端回调页面带 token 参数
```

## 五、JWT Token 设计

### 5.1 Access Token (RS256)

```json
{
  "header": {
    "alg": "RS256",
    "typ": "JWT"
  },
  "payload": {
    "sub": "user_uuid",
    "email": "user@example.com",
    "role": "user",
    "iat": 1700000000,
    "exp": 1700003600,
    "jti": "token_unique_id"
  }
}
```

- 有效期: 1 小时
- 私钥签名，公钥验证
- 不包含敏感信息

### 5.2 Refresh Token

- 格式: `rt_<36字节随机字符串>`
- 有效期: 30 天
- SHA-256 哈希后存储
- 支持设备级管理
- 注销时批量撤销

## 六、Kitex 中间件集成

### 6.1 AuthMiddleware

```go
// middleware/auth.go
func AuthMiddleware(next endpoint.Endpoint) endpoint.Endpoint {
    return func(ctx context.Context, req, resp interface{}) error {
        token := extractToken(ctx)
        claims, err := jwt.ParseWithClaims(token, &Claims{}, publicKey)
        if err != nil {
            return errs.New(401, "UNAUTHORIZED")
        }
        ctx = context.WithValue(ctx, CtxKeyUserID, claims.Sub)
        ctx = context.WithValue(ctx, CtxKeyRole, claims.Role)
        return next(ctx, req, resp)
    }
}

// 路由注册时包裹
svr := service.NewServer(handler,
    server.WithMiddleware(AuthMiddleware),
)
```

### 6.2 白名单（无需鉴权接口）

```go
var publicPaths = map[string]bool{
    "CreateProject":        false,  // 需要登录
    "GetProject":           false,  // 需要登录
    "AuthLogin":            true,   // 公开
    "AuthRegister":         true,   // 公开
    "AuthRefresh":          true,   // 公开
    "AuthOAuthCallback":    true,   // 公开
}
```

## 七、权限模型 (RBAC)

### 7.1 角色定义

| 角色 | 权限 |
|------|------|
| `admin` | 全部权限 + 管理面板 + 用户管理 + 积分充值 |
| `user` | 创建/管理自己的项目、查看对话、使用 API |
| `viewer` | 仅查看分享的项目 |

### 7.2 资源级权限

```go
// 项目操作权限检查
func (s *Service) checkProjectAccess(ctx context.Context, projectID string) error {
    userID := ctx.Value(CtxKeyUserID).(string)
    role := ctx.Value(CtxKeyRole).(string)

    if role == "admin" { return nil }

    owner, err := s.store.GetProjectOwner(projectID)
    if err != nil { return err }
    if owner != userID {
        return errs.New(403, "FORBIDDEN")
    }
    return nil
}
```

### 7.3 鉴权中间件链

```
请求 → RateLimit → Auth → CheckProjectAccess → Handler
                                  ↑
                            仅 /api/project/* 路由
```

## 八、积分系统

### 8.1 积分规则

| 操作 | 积分变动 | 说明 |
|------|---------|------|
| 创建项目 | -10 | 每次生成消耗 |
| 每日登录 | +5 | 每天限 1 次 |
| 分享被查看 | +2 | 每次有效查看 |
| 邀请注册 | +20 | 被邀请人首次生成后 |
| 管理员充值 | +N | 后台操作 |

### 8.2 积分检查中间件

```go
func CreditCheckMiddleware(next endpoint.Endpoint) endpoint.Endpoint {
    return func(ctx context.Context, req, resp interface{}) error {
        if method, ok := endpoint.GetMethod(ctx); ok && method == "CreateProject" {
            bal, _ := store.GetCredits(userID)
            if bal < 10 {
                return errs.New(402, "INSUFFICIENT_CREDITS")
            }
            store.DeductCredits(userID, 10, "project_create", projectID)
        }
        return next(ctx, req, resp)
    }
}
```

## 九、API Key 管理 (BYOK 增强)

### 9.1 加密方案

```
plaintext → AES-256-GCM(plaintext, DEK) → ciphertext
DEK → KMS(DEK, master_key) → encrypted_DEK

存储: encrypted_DEK | ciphertext (分列存储)
```

### 9.2 API Key 安全约束

- 前端永远只返回掩码: `sk-***abcd`
- 后端代理所有 LLM 调用，Key 不下发
- 使用独立 KMS Key 加密存储
- 审计日志记录 Key 的使用记录

## 十、安全措施

### 10.1 防护清单

| 措施 | 实现 |
|------|------|
| 密码强度 | 最小 8 位，含大小写+数字+符号 |
| 登录限流 | Redis 滑动窗口，5 次/分钟/IP |
| Token 轮换 | 每次 Refresh 换新 Refresh Token |
| SQL 注入 | 参数化查询 |
| XSS | CSP Header + 输出转义 |
| CSRF | SameSite Cookie + CSRF Token |
| HTTPS | TLS 1.3，强制 HSTS |
| 审计日志 | 关键操作记录到 audit_log 表 |

### 10.2 审计日志表

```sql
CREATE TABLE audit_logs (
    id          BIGINT AUTO_INCREMENT PRIMARY KEY,
    user_id     VARCHAR(36),
    action      VARCHAR(64)  NOT NULL,   -- 'login' | 'create_project' | 'delete_project' | 'admin_grant'
    resource    VARCHAR(128),            -- 'project:uuid' | 'user:uuid'
    details     JSON,                    -- 操作详情
    ip          VARCHAR(45),
    user_agent  VARCHAR(512),
    created_at  BIGINT NOT NULL,

    INDEX idx_user_time (user_id, created_at),
    INDEX idx_action (action, created_at)
);
```

## 十一、实施路线

| 阶段 | 内容 | 工期 |
|------|------|------|
| Phase 1 | JWT 认证 + 注册/登录/刷新 API | 2 天 |
| Phase 2 | RBAC 中间件 + 项目权限隔离 | 1 天 |
| Phase 3 | OAuth2 登录 (Google/GitHub) | 1 天 |
| Phase 4 | 积分系统 + 额度检查 | 1 天 |
| Phase 5 | API Key 加密存储 (KMS) | 1 天 |
| Phase 6 | 审计日志 + 安全加固 | 1 天 |
| **合计** | | **7 天** |
