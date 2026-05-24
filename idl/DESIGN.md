# Btoms IDL 接口设计文档

> **版本**: v1.0  
> **IDL 语法**: Apache Thrift  
> **生成日期**: 2026-05-24  
> **文件结构**:
> - `idl/common.thrift` — 通用类型 (错误码、分页、基础响应)
> - `idl/types.thrift` — 业务类型 (项目、智能体、SSE 事件、版本、用户)
> - `idl/ttoms_service.thrift` — RPC 服务接口定义

---

## 一、通用类型 (`common.thrift`)

### 1.1 ErrorCode — 统一错误码

| 枚举值 | 编号 | 含义 | 触发场景 |
|---|---|---|---|
| `OK` | 0 | 成功 | 一切正常 |
| `INVALID_PARAM` | 1001 | 客户端参数错误 | 请求体格式不正确、必填字段缺失、字段值越界 |
| `UNAUTHORIZED` | 1002 | 未登录 | token 无效或过期 |
| `FORBIDDEN` | 1003 | 无权限 | 已登录但无权访问目标资源（如查看他人项目） |
| `RATE_LIMITED` | 1004 | 触发限流 | 短时间请求过多 |
| `PROJECT_NOT_FOUND` | 2001 | 项目不存在 | project_id 无效或已软删除 |
| `INSUFFICIENT_CREDITS` | 2002 | 积分不足 | 用户余量不够支付本次生成 |
| `PROJECT_STATE_CONFLICT` | 2003 | 状态冲突 | 对非空闲状态的项目执行不兼容操作（如正在生成中再次提交） |
| `SLOT_VALIDATION_FAILED` | 2004 | 槽位校验失败 | 槽位字段值超出合法范围或枚举非法 |
| `PROMPT_TOO_LONG` | 2005 | prompt 超长 | 用户输入超出设定的字符上限 |
| `INTERNAL_ERROR` | 5000 | 未分类内部错误 | 不应被用户感知的兜底错误 |
| `LLM_CALL_FAILED` | 5001 | LLM 调用失败 | 超时 / 配额耗尽 / provider 返回错误 |
| `PIPELINE_EXECUTION_ERROR` | 5002 | Eino 编排异常 | 智能体链执行中出现非 LLM 的系统错误 |
| `STORAGE_ERROR` | 5003 | 存储异常 | 数据库 / 对象存储不可用 |

**设计说明**: HTTP 状态码管传输层（200/4xx/5xx），`ErrorCode` 管业务层。即使 HTTP 200，`BaseResp.code` 也可能非 0。

---

### 1.2 BaseResp — 通用响应体

| 字段 | 类型 | 必填 | 含义 |
|---|---|---|---|
| `code` | `ErrorCode` | 是 | 业务层错误码，`OK(0)` 表示成功 |
| `message` | `string` | 是 | 人类可读的错误描述，成功时为 `"ok"` |
| `trace_id` | `string` | 否 | 链路追踪 ID，前后端日志关联，用于排障反馈 |

**使用约定**: 所有非长连接的 RPC 方法通过 `throws (1: BaseResp error)` 返回异常。当 `code != OK` 时，响应的业务字段不可信。

---

### 1.3 PageRequest — 分页请求

| 字段 | 类型 | 必填 | 默认值 | 含义 |
|---|---|---|---|---|
| `cursor` | `string` | 否 | 空 | 分页游标，首次请求不传，后续传上次响应中的 `next_cursor` |
| `limit` | `i32` | 否 | 20 | 每页条数，范围 [1, 100] |

---

### 1.4 PageResponse — 分页响应通用字段

| 字段 | 类型 | 必填 | 含义 |
|---|---|---|---|
| `has_more` | `bool` | 是 | 是否还有更多数据 |
| `next_cursor` | `string` | 否 | 下一页游标，无下一页时为空 |
| `total_count` | `i64` | 否 | 总记录数，大表场景可省略以提升性能 |

**设计说明**: 使用 cursor 而非 offset 分页。offset 在数据频繁新增时会导致重复或遗漏，且大数据量下 `OFFSET N` 全表扫描性能差。

---

## 二、项目相关类型 (`types.thrift`)

### 2.1 ProjectStatus — 项目生命周期状态

| 枚举值 | 含义 |
|---|---|
| `PENDING` | 项目已创建，等待用户补充槽位或触发生成 |
| `RUNNING` | Eino 多智能体编排执行中 |
| `SUCCEEDED` | 生成成功，可查看/分享结果 |
| `FAILED` | 生成失败（含重试耗尽后的失败） |
| `CANCELLED` | 用户主动取消 |

**状态机**: `PENDING → RUNNING → SUCCEEDED | FAILED`，`PENDING/RUNNING → CANCELLED`。终态（`SUCCEEDED`/`FAILED`/`CANCELLED`）不可再变更。

---

### 2.2 ProjectSummary — 项目摘要

用于列表场景，不含完整动画数据和版本链。

| 字段 | 类型 | 必填 | 含义 |
|---|---|---|---|
| `project_id` | `string` | 是 | UUID v4，全局唯一标识 |
| `title` | `string` | 是 | 项目标题，由 LLM 从 prompt 提取或用户手动修改 |
| `status` | `ProjectStatus` | 是 | 当前生命周期状态 |
| `created_at` | `i64` | 是 | 创建时间，Unix 秒级时间戳 |
| `completed_at` | `i64` | 否 | 完成时间，`SUCCEEDED` 或 `FAILED` 时填充 |
| `algorithm_type` | `string` | 否 | 识别的算法类型，如 `"Dijkstra"`、`"BFS"` |
| `thumbnail_url` | `string` | 否 | 结果缩略图 URL |
| `credits_consumed` | `i32` | 否 | 本次项目消耗积分 |

---

### 2.3 ProjectSlots — 槽位字段

槽位填充机制的核心——区分"该用户给的"和"该机器定的"。

| 字段 | 类型 | 必填 | 范围/枚举 | 含义 | 填充方 |
|---|---|---|---|---|---|
| `algorithm_type` | `string` | 否 | Dijkstra / BFS / DFS / quicksort / mergesort / ... | 算法类型标识符 | 用户优先，LLM 推断兜底 |
| `data_channel_count` | `i32` | 否 | [1, 50] | 数据通道数量，即可视化中的边数 | 硬编码关键槽位 |
| `processing_stage_count` | `i32` | 否 | [2, 30] | 处理阶段数量，即节点列数 | 硬编码关键槽位 |
| `layout_strategy` | `string` | 否 | circle / grid / tree / force | 节点布局策略 | LLM 推断槽位 |
| `start_node` | `string` | 否 | — | 起始节点标签 | 用户可选提供 |
| `end_node` | `string` | 否 | — | 终止节点标签 | 用户可选提供 |
| `visual_theme` | `string` | 否 | light / dark / sunset | 可视化配色主题 | LLM 推断槽位 |
| `animation_speed_ms` | `i32` | 否 | [200, 3000] | 单步动画时长（毫秒），默认 800 | LLM 推断槽位 |

**设计说明**: 所有字段均为 `optional`。硬编码关键槽位缺失时触发 `SLOT_FILL_NEEDED` 事件追问用户；LLM 推断槽位缺失时不追问，由机器自行决定默认值。显式传入的槽位跳过 LLM 推断，省 token + 提确定性。

---

### 2.4 ProjectDetail — 项目详情

用于详情页和分享页，包含完整编排结果。

| 字段 | 类型 | 必填 | 含义 |
|---|---|---|---|
| `project_id` | `string` | 是 | UUID v4 |
| `title` | `string` | 是 | 项目标题 |
| `status` | `ProjectStatus` | 是 | 当前状态 |
| `prompt` | `string` | 是 | 用户原始输入文本 |
| `slots` | `ProjectSlots` | 是 | 最终生效的槽位（用户传入 + LLM 推断的合并结果） |
| `created_at` | `i64` | 是 | 创建时间 |
| `completed_at` | `i64` | 否 | 完成时间 |
| `owner_id` | `string` | 否 | 所属用户 ID |
| `error_message` | `string` | 否 | `FAILED` 时的错误描述 |
| `result_url` | `string` | 否 | 完整动画 JSON / HTML 的 CDN 地址 |
| `share_url` | `string` | 否 | 分享链接 |
| `total_steps` | `i32` | 否 | 编排中 Agent 执行总步数 |
| `duration_ms` | `i32` | 否 | 编排总耗时（毫秒） |
| `credits_consumed` | `i32` | 否 | 消耗积分 |

---

### 2.5 CreateProjectRequest — 创建项目请求

| 字段 | 类型 | 必填 | 含义 |
|---|---|---|---|
| `prompt` | `string` | 是 | 用户自然语言描述，如 `"展示一下 Dijkstra 算法的流程，包含 3 个处理阶段和 4 条数据通道"` |
| `slots` | `ProjectSlots` | 否 | 可选预填槽位——用户如果在输入中已明确参数，可直接填入以减少追问轮次 |

---

### 2.6 CreateProjectResponse — 创建项目响应

| 字段 | 类型 | 必填 | 含义 |
|---|---|---|---|
| `project_id` | `string` | 是 | 新创建的项目 ID |
| `title` | `string` | 是 | 从 prompt 中提取或 LLM 生成的项目标题 |
| `status` | `ProjectStatus` | 是 | 项目状态——`PENDING` 或 `RUNNING` |
| `stream_url` | `string` | 是 | SSE 流连接地址，前端通过 `EventSource` 连接接收进度 |

---

### 2.7 其他项目操作类型

#### ProjectListRequest / ProjectListResponse

| 字段 | 类型 | 必填 | 含义 |
|---|---|---|---|
| `cursor` | `string` | 否 | 分页游标 |
| `limit` | `i32` | 否 | 每页条数，默认 20 |

| 字段 | 类型 | 必填 | 含义 |
|---|---|---|---|
| `projects` | `list<ProjectSummary>` | 是 | 项目摘要列表 |
| `has_more` | `bool` | 是 | 是否还有更多 |
| `next_cursor` | `string` | 否 | 下一页游标 |

#### UpdateProjectRequest

| 字段 | 类型 | 必填 | 含义 |
|---|---|---|---|
| `project_id` | `string` | 是 | 目标项目 |
| `title` | `string` | 否 | 新标题 |
| `is_archived` | `bool` | 否 | 是否归档——归档后不再出现在默认列表 |

---

## 三、智能体执行追踪 (`types.thrift`)

### 3.1 AgentKind — 智能体分级

| 枚举值 | 含义 | 示例 |
|---|---|---|
| `LLM_AGENT` | 大模型驱动 | 理解智能体、图数据定义智能体、视觉编码智能体 |
| `WORKER` | 纯代码计算 | 布局计算者、质量校验 Agent 中的语法检查 |

**设计理念**: "AI 决定做什么，代码决定怎么做"——`LLM_AGENT` 负责模糊→结构化的转换，`WORKER` 负责确定的数值计算和规则校验。

---

### 3.2 AgentStatus — 智能体状态

| 枚举值 | 含义 |
|---|---|
| `AGENT_PENDING` | 尚未执行 |
| `AGENT_RUNNING` | 执行中 |
| `AGENT_RETRYING` | 重试中（上一次失败后自动重试） |
| `AGENT_SUCCEEDED` | 执行成功 |
| `AGENT_FAILED` | 执行失败 |
| `AGENT_SKIPPED` | 因上游失败被跳过 |

---

### 3.3 AgentStep — 单步执行元信息

每个 `AgentStep` 对应前端时间线 UI 上的一张卡片。

| 字段 | 类型 | 必填 | 含义 |
|---|---|---|---|
| `step_id` | `string` | 是 | 步骤唯一 ID |
| `agent_name` | `string` | 是 | 智能体名称：`"graph_definer"` / `"layout_calculator"` / `"prompt_assembler"` / `"code_generator"` / `"quality_checker"` |
| `kind` | `AgentKind` | 是 | 智能体类型 |
| `status` | `AgentStatus` | 是 | 当前状态 |
| `started_at` | `i64` | 否 | 开始时间 |
| `finished_at` | `i64` | 否 | 结束时间 |
| `duration_ms` | `i32` | 否 | 执行耗时 |
| `retry_count` | `i32` | 否 | 当前已重试次数 |≥ 1 表示发生过错误重试|
| `error_message` | `string` | 否 | 失败原因简述 |
| `summary` | `string` | 否 | 本步摘要——如 `"定义 5 个阶段 × 4 条通道的图结构"` |

---

## 四、SSE 事件 (`types.thrift`)

### 4.1 SSEEventType — 事件类型枚举

| 枚举值 | 编号 | 含义 | 前端行为 |
|---|---|---|---|
| `PROJECT_STARTED` | 0 | 编排流程启动 | 展示项目标题、激活进度条 |
| `AGENT_STARTED` | 1 | 某个智能体开始执行 | 时间线卡片状态 → `RUNNING` |
| `AGENT_PROGRESS` | 2 | LLM token 增量输出 | 追加增量文本到对应卡片 |
| `AGENT_COMPLETED` | 3 | 某个智能体执行完成 | 时间线卡片状态 → `SUCCEEDED` |
| `AGENT_FAILED` | 4 | 某个智能体执行失败 | 展示错误信息，等待重试或回退 |
| `AGENT_RETRYING` | 5 | 智能体进入重试 | 展示重试计数，卡片闪烁 |
| `SLOT_FILL_NEEDED` | 6 | 需要用户补充槽位 | 弹窗/内联表单展示缺项（最多 3 个） |
| `PROJECT_COMPLETED` | 7 | 终态：成功 | 加载代码到 iframe，关闭 SSE 连接 |
| `PROJECT_FAILED` | 8 | 终态：失败 | 展示失败原因和重试入口 |
| `HEARTBEAT` | 9 | 心跳 | 无操作，仅保持连接，每 15s 一次 |

**前端 `EventSource` 监听模式**:

```js
// 按事件类型分发
es.addEventListener('agent_completed', handleAgentCompleted);
es.addEventListener('project_completed', handleProjectCompleted);

// SSE data 字段为 SSEEvent 的 JSON 序列化
function handleAgentCompleted(e) {
    const event = JSON.parse(e.data);
    const { agent_step } = event;
    // agent_step.status === AGENT_SUCCEEDED
}
```

---

### 4.2 SlotFillPrompt — 槽位追问消息

| 字段 | 类型 | 必填 | 含义 |
|---|---|---|---|
| `slot_name` | `string` | 是 | 缺失的槽位字段名，对应 `ProjectSlots` 中的 field name |
| `question` | `string` | 是 | 人类可读的提问，如 `"请问这次展示的是哪种算法？例如 Dijkstra 或 BFS"` |
| `suggestions` | `list<string>` | 否 | 建议答案列表，如 `["Dijkstra", "BFS", "DFS", "A*"]`，供快速点选 |

---

### 4.3 SSEEvent — 统一事件载荷

所有 SSE 事件复用同一结构，前端按 `type` 字段分发，按需读取不同可选字段。

| 字段 | 类型 | 必填 | 含义 | 关联事件类型 |
|---|---|---|---|---|
| `type` | `SSEEventType` | 是 | 事件类型 | 全部 |
| `project_id` | `string` | 是 | 所属项目 ID——前端校验是否当前项目 | 全部 |
| `timestamp` | `i64` | 是 | 事件发送时间戳 (Unix 秒) | 全部 |
| `agent_step` | `AgentStep` | 否 | 智能体执行元信息 | `AGENT_STARTED` / `AGENT_COMPLETED` / `AGENT_FAILED` / `AGENT_RETRYING` |
| `delta_text` | `string` | 否 | 增量输出的 token 文本 | `AGENT_PROGRESS` |
| `slot_prompt` | `SlotFillPrompt` | 否 | 缺失槽位追问 | `SLOT_FILL_NEEDED` |
| `final_result_url` | `string` | 否 | 最终生成代码的 URL | `PROJECT_COMPLETED` |
| `error` | `BaseResp` | 否 | 错误详情 | `PROJECT_FAILED` / `AGENT_FAILED` |

**设计说明**: 所有字段复用一个 struct 而非每种事件独立 struct，前端类型判断成本最低——`switch(event.type)` 后按关联事件类型读取对应 optional 字段即可。

---

## 五、版本管理 (`types.thrift`)

### 5.1 VersionStatus — 版本状态

| 枚举值 | 含义 |
|---|---|
| `PENDING` | 生成中，尚未出结果 |
| `SUCCESS` | 代码生成并通过质量校验 |
| `FAILED` | 重试耗尽后失败 |
| `ROLLED_BACK` | 被回退操作的源版本标记 |

---

### 5.2 VersionEntry — 版本链节点

每条 `VersionEntry` 是 DAG 版本链中的一个节点，通过 `parent_version` 追溯生成路径。

| 字段 | 类型 | 必填 | 含义 |
|---|---|---|---|
| `version_id` | `string` | 是 | UUID 主键 |
| `version_tag` | `string` | 是 | 语义化版本标签，如 `"v1"`、`"v2"`、`"v3"` |
| `parent_version` | `string` | 否 | 父版本标签——`null` 表示根版本 (v1)，非 null 表示从哪个版本生成或分支 |
| `status` | `VersionStatus` | 是 | 当前版本状态 |
| `error_log` | `string` | 否 | JSON 格式失败详情：`{"attempt":3,"last_error":"D3 v7 中 d3.event 已废弃"}` |
| `token_usage` | `i32` | 否 | 本次生成消耗的 LLM token 数 |
| `created_at` | `i64` | 是 | 版本创建时间 |
| `code_length` | `i32` | 否 | 生成代码的字符数 |

**DAG 示例**:

```
v1 (root, parent=null, success)
 ├── v2 (parent="v1", success)
 │    ├── v3 (parent="v2", failed → auto_rollback to v2)
 │    └── v4 (parent="v2", success, 从 v2 分支)
 └── v5 (parent="v1", success, 从 v1 另起分支)
```

---

### 5.3 VersionListResponse — 版本列表

| 字段 | 类型 | 必填 | 含义 |
|---|---|---|---|
| `project_id` | `string` | 是 | 所属项目 |
| `current_version` | `string` | 是 | 当前生效的版本标签 |
| `versions` | `list<VersionEntry>` | 是 | 按创建时间正序的完整版本列表 |

---

### 5.4 RollbackRequest — 回退请求

| 字段 | 类型 | 必填 | 含义 |
|---|---|---|---|
| `project_id` | `string` | 是 | 目标项目 |
| `target_version` | `string` | 是 | 要回退到的目标版本标签，如 `"v1"` |

---

### 5.5 RollbackResponse — 回退响应

| 字段 | 类型 | 必填 | 含义 |
|---|---|---|---|
| `project_id` | `string` | 是 | 项目 ID |
| `from_version` | `string` | 是 | 回退前的当前版本 |
| `to_version` | `string` | 是 | 回退到的目标版本 |
| `status` | `string` | 是 | `"rolled_back"` |

**回退行为**:
- `projects.current_version` → `target_version`
- 对话历史 (`sessions`) 全量保留——Eino Memory Manager 可读取失败路径上下文
- 中间版本不删除，版本链完整保留

---

### 5.6 CodeContentResponse — 代码内容

| 字段 | 类型 | 必填 | 含义 |
|---|---|---|---|
| `project_id` | `string` | 是 | 所属项目 |
| `version_id` | `string` | 是 | 版本 UUID |
| `version_tag` | `string` | 是 | 版本标签 |
| `code_content` | `string` | 是 | 完整 D3.js HTML 代码，含 `<script>` 标签和 `<style>` |
| `created_at` | `i64` | 是 | 生成时间 |

---

## 六、槽位填充交互 (`types.thrift`)

### 6.1 SlotSubmitRequest — 槽位提交

| 字段 | 类型 | 必填 | 含义 |
|---|---|---|---|
| `project_id` | `string` | 是 | 目标项目 |
| `answers` | `map<string,string>` | 是 | key=槽位字段名（与 `ProjectSlots` field name 一致），value=用户答案 |

**示例**:
```json
{
    "project_id": "550e8400-...",
    "answers": {
        "algorithm_type": "Dijkstra",
        "data_channel_count": "4"
    }
}
```

使用 `map` 而非 struct 的原因：槽位字段可能随迭代扩展，`map` 避免前端频繁更新 proto 代码生成。

---

### 6.2 SlotMissingResponse — 缺失槽位查询

| 字段 | 类型 | 必填 | 含义 |
|---|---|---|---|
| `project_id` | `string` | 是 | 目标项目 |
| `missing_slots` | `list<SlotFillPrompt>` | 是 | 未填充的槽位列表——最多 3 个，按优先级降序 |

---

## 七、对话记录 (`types.thrift`)

### 7.1 SessionMessage — 对话消息

对应 `sessions` 表一行。

| 字段 | 类型 | 必填 | 含义 |
|---|---|---|---|
| `session_id` | `string` | 是 | 消息 UUID |
| `project_id` | `string` | 是 | 所属项目 |
| `role` | `string` | 是 | `"user"` / `"assistant"` / `"system"` |
| `content` | `string` | 是 | 消息正文 |
| `slot_context` | `string` | 否 | JSON 序列化的槽位快照——记录该轮对话时各槽位的值，供 Eino Memory Manager 重建上下文 |
| `timestamp` | `i64` | 是 | 消息发送时间 |

---

### 7.2 ConversationListResponse — 对话历史

| 字段 | 类型 | 必填 | 含义 |
|---|---|---|---|
| `project_id` | `string` | 是 | 所属项目 |
| `messages` | `list<SessionMessage>` | 是 | 按时间正序的消息列表 |
| `next_cursor` | `string` | 否 | 下一页游标 |
| `has_more` | `bool` | 是 | 是否还有更多 |

---

## 八、用户与 API Key (`types.thrift`)

### 8.1 UserInfo — 用户信息

| 字段 | 类型 | 必填 | 含义 |
|---|---|---|---|
| `user_id` | `string` | 是 | 用户 UUID |
| `email` | `string` | 是 | 邮箱 |
| `display_name` | `string` | 否 | 显示名称 |
| `avatar_url` | `string` | 否 | 头像 URL |
| `credits_balance` | `i32` | 是 | 当前积分余额 |
| `created_at` | `i64` | 是 | 注册时间 |

---

### 8.2 BYOKConfig — 用户自带 API Key

BYOK = Bring Your Own Key。用户自行接入 LLM Key，后端代为调用。

| 字段 | 类型 | 必填 | 含义 |
|---|---|---|---|
| `provider` | `string` | 是 | 服务商：`"openai"` / `"anthropic"` / `"ark"` / `"gemini"` |
| `api_key_masked` | `string` | 否 | 掩码展示：`"sk-***1234"`——**永远不回传明文** |
| `base_url` | `string` | 否 | 自定义 API 端点，自托管/代理场景使用 |
| `model_override` | `string` | 否 | 模型覆写名，不填则用 provider 默认模型 |
| `enabled` | `bool` | 是 | 是否启用 BYOK——为 `false` 时使用平台默认 Key |
| `updated_at` | `i64` | 否 | 最后更新时间 |

**安全约束**:
- API Key 由后端 AES-256-GCM 加密存储
- 查询时永远返回掩码
- 使用时代理调用，Key 不下发到前端

---

### 8.3 ValidateAPIKeyRequest — Key 校验请求

| 字段 | 类型 | 必填 | 含义 |
|---|---|---|---|
| `api_key` | `string` | 是 | 用户原始 Key（仅此一次性传输） |
| `provider` | `string` | 是 | 服务商标识 |
| `base_url` | `string` | 否 | 自定义端点 |

---

### 8.4 ValidateAPIKeyResponse — Key 校验响应

| 字段 | 类型 | 必填 | 含义 |
|---|---|---|---|
| `valid` | `bool` | 是 | 校验是否通过 |
| `provider` | `string` | 否 | 回显服务商 |
| `model` | `string` | 否 | 实际可用模型名，如 `"gpt-4o"`——通过后此字段才有效 |
| `error_code` | `string` | 否 | 失败错误码：`"invalid_api_key"` / `"network_error"` / `"quota_exceeded"` |
| `error_message` | `string` | 否 | 失败原因的人类可读描述 |

---

### 8.5 TokenUsageReport — 用量报告

| 字段 | 类型 | 必填 | 含义 |
|---|---|---|---|
| `total_tokens` | `i32` | 是 | 累计总 token 消耗 |
| `project_count` | `i32` | 是 | 生成过的项目总数 |
| `monthly_tokens` | `i32` | 否 | 当月 token 消耗 |
| `monthly_limit` | `string` | 否 | 月度限额，未设限为 `"unlimited"` |

---

## 九、服务接口总览 (`ttoms_service.thrift`)

### 9.1 项目管理

| 方法 | HTTP 映射 | 含义 |
|---|---|---|
| `CreateProject(CreateProjectRequest)` | `POST /api/project/create` | 创建项目并启动编排 |
| `GetProject(project_id)` | `GET /api/project/{id}` | 查询项目详情 |
| `ListProjects(ProjectListRequest)` | `GET /api/projects` | 项目列表 |
| `UpdateProject(UpdateProjectRequest)` | `PATCH /api/project/{id}` | 重命名/归档 |
| `DeleteProject(project_id)` | `DELETE /api/project/{id}` | 软删除 |

### 9.2 槽位填充

| 方法 | HTTP 映射 | 含义 |
|---|---|---|
| `GetMissingSlots(project_id)` | `GET /api/project/{id}/slots/missing` | 查询缺失槽位 |
| `SubmitSlots(SlotSubmitRequest)` | `POST /api/project/{id}/slots/submit` | 提交槽位答案 |

### 9.3 版本管理

| 方法 | HTTP 映射 | 含义 |
|---|---|---|
| `ListVersions(project_id)` | `GET /api/project/{id}/versions` | 版本列表 |
| `RollbackVersion(RollbackRequest)` | `POST /api/project/{id}/rollback` | 代码级回退 |
| `GetVersionCode(project_id, version_id)` | `GET /api/project/{id}/versions/{vid}` | 获取版本代码 |

### 9.4 对话历史

| 方法 | HTTP 映射 | 含义 |
|---|---|---|
| `GetConversation(project_id, cursor)` | `GET /api/project/{id}/conversation` | 对话历史 |

### 9.5 用户与 Key

| 方法 | HTTP 映射 | 含义 |
|---|---|---|
| `GetUserProfile()` | `GET /api/user/profile` | 用户信息 |
| `GetBYOKConfig()` | `GET /api/user/byok` | 查询 Key 配置（掩码） |
| `UpdateBYOKConfig(BYOKConfig)` | `PUT /api/user/byok` | 更新 Key 配置 |
| `ValidateAPIKey(ValidateAPIKeyRequest)` | `POST /api/llm/validate` | 校验 Key 有效性 |
| `GetTokenUsage()` | `GET /api/user/token-usage` | Token 用量报告 |

### 9.6 不在 IDL 中的接口

| 接口 | 含义 | 原因 |
|---|---|---|
| `GET /api/project/{id}/stream` | SSE 长连接 | Thrift 不适合流式长连接，由 HTTP Gateway 直接处理，按 `SSEEvent` 格式推送 |

---

## 十、附录：文件间依赖关系

```
ttoms_service.thrift
    ├── include "common.thrift"      → BaseResp, ErrorCode, PageRequest, PageResponse
    └── include "types.thrift"       → 所有业务 struct/enum
            └── include "common.thrift"  → SSEEvent 内部引用 BaseResp
```

所有 RPC 方法使用 `throws (1: common.BaseResp error)` 返回业务异常。当 `error.code != OK` 时，方法返回值不可信。
