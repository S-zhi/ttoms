namespace go ttoms.types
namespace py ttoms.types

include "common.thrift"

// ============================================================
// 1. 项目相关
// ============================================================

/**
 * 项目生命周期状态
 *
 * 状态机:
 *   PENDING ─→ RUNNING ─→ SUCCEEDED
 *                      ↘ FAILED
 *                      ↘ CANCELLED
 * 终态不可再变更
 */
enum ProjectStatus {
    PENDING   = 0,
    RUNNING   = 1,
    SUCCEEDED = 2,
    FAILED    = 3,
    CANCELLED = 4,
}

/** 项目摘要 (列表场景, 不含完整动画数据) */
struct ProjectSummary {
    1: required string         project_id,
    2: required string         title,
    3: required ProjectStatus  status,
    4: required i64            created_at,
    5: optional i64            completed_at,
    6: optional string         algorithm_type,
    7: optional string         thumbnail_url,
    8: optional i32            credits_consumed,
}

/**
 * 槽位字段 (槽位填充机制的核心)
 *
 * 所有字段可选; 缺失由 UnderstandAgent 推断或反问用户
 * 显式传入时跳过 LLM 推断, 省 token + 提确定性
 */
struct ProjectSlots {
    1: optional string algorithm_type,         // Dijkstra / BFS / DFS / quicksort 等
    2: optional i32    data_channel_count,     // 边数 [1, 50]
    3: optional i32    processing_stage_count, // 节点数 [2, 30]
    4: optional string layout_strategy,        // circle / grid / tree / force
    5: optional string start_node,
    6: optional string end_node,
    7: optional string visual_theme,           // light / dark / sunset
    8: optional i32    animation_speed_ms,     // 每步动画时长 [200, 3000], 默认 800
}

/** 项目详情 (含完整结果, 用于详情/分享页) */
struct ProjectDetail {
    1:  required string         project_id,
    2:  required string         title,
    3:  required ProjectStatus  status,
    4:  required string         prompt,
    5:  required ProjectSlots   slots,            // 最终生效槽位 (传入+推断的合并)
    6:  required i64            created_at,
    7:  optional i64            completed_at,
    8:  optional string         owner_id,
    9:  optional string         error_message,
   10:  optional string         result_url,       // 完整动画 JSON 的 CDN 地址
   11:  optional string         share_url,
   12:  optional i32            total_steps,
   13:  optional i32            duration_ms,
   14:  optional i32            credits_consumed,
}

// ============================================================
// 2. Agent 执行追踪
// ============================================================

/**
 * Agent 分级
 *   LLM_AGENT: 大模型驱动 (理解/图设计/视觉编码)
 *   WORKER:    纯代码计算 (布局/算法/动画)
 * 设计理念: "AI 决定做什么, 代码决定怎么做"
 */
enum AgentKind {
    LLM_AGENT = 0,
    WORKER    = 1,
}

enum AgentStatus {
    AGENT_PENDING   = 0,
    AGENT_RUNNING   = 1,
    AGENT_RETRYING  = 2,
    AGENT_SUCCEEDED = 3,
    AGENT_FAILED    = 4,
    AGENT_SKIPPED   = 5,
}

/** 单步 Agent 元信息 (时间线 UI 一张卡片) */
struct AgentStep {
    1:  required string       step_id,
    2:  required string       agent_name,
    3:  required AgentKind    kind,
    4:  required AgentStatus  status,
    5:  optional i64          started_at,
    6:  optional i64          finished_at,
    7:  optional i32          duration_ms,
    8:  optional i32          retry_count,
    9:  optional string       error_message,
   10:  optional string       summary,
}

// ============================================================
// 3. SSE 事件
// ============================================================

/** SSE event 字段枚举, 前端 addEventListener 监听 */
enum SSEEventType {
    PROJECT_STARTED   = 0,
    AGENT_STARTED     = 1,
    AGENT_PROGRESS    = 2,    // 流式 token 增量
    AGENT_COMPLETED   = 3,
    AGENT_FAILED      = 4,
    AGENT_RETRYING    = 5,
    SLOT_FILL_NEEDED  = 6,    // 需要用户回答缺失槽位
    PROJECT_COMPLETED = 7,    // 终态事件, 之后关闭连接
    PROJECT_FAILED    = 8,
    HEARTBEAT         = 9,    // 防反代断开, 每 15s 一次
}

/** 槽位反问消息 (SLOT_FILL_NEEDED 事件携带) */
struct SlotFillPrompt {
    1: required string       slot_name,
    2: required string       question,
    3: optional list<string> suggestions,
}

/**
 * 统一 SSE 事件载荷 (data 字段 JSON 序列化)
 *
 * 所有事件复用同一 struct, payload 字段按需填充,
 * 前端类型判断成本最低.
 */
struct SSEEvent {
    1: required SSEEventType    type,
    2: required string          project_id,
    3: required i64             timestamp,
    4: optional AgentStep       agent_step,        // AGENT_* 事件
    5: optional string          delta_text,        // AGENT_PROGRESS
    6: optional SlotFillPrompt  slot_prompt,       // SLOT_FILL_NEEDED
    7: optional string          final_result_url,  // PROJECT_COMPLETED
    8: optional common.BaseResp error,             // *_FAILED
}

// ============================================================
// 4. 用户 / 额度 / BYOK
// ============================================================

/** 用户基本信息 */
struct UserInfo {
    1: required string  user_id,
    2: required string  email,
    3: optional string  display_name,
    4: optional string  avatar_url,
    5: required i32     credits_balance,    // 当前积分余额
    6: required i64     created_at,
}

/**
 * 用户自带 API Key (BYOK = Bring Your Own Key)
 *
 * 安全约束:
 *   - 后端加密存储 (AES-GCM + KMS)
 *   - 永远不回传明文, 仅返回掩码 (sk-***xxxx)
 *   - 使用时由后端代理调用, key 不下发到前端
 */
struct BYOKConfig {
    1: required string provider,           // "openai" / "anthropic" / "ark" / "gemini"
    2: optional string api_key_masked,     // 仅展示用: sk-***1234
    3: optional string base_url,           // 自托管/代理可填
    4: optional string model_override,     // 模型覆写
    5: required bool   enabled,
    6: optional i64    updated_at,
}

/** 积分变动流水 */
struct CreditTransaction {
    1: required string trx_id,
    2: required string user_id,
    3: required i32    delta,              // 正=充值/补偿, 负=消耗
    4: required string reason,             // "project_generate" / "admin_topup" 等
    5: optional string related_project_id,
    6: required i64    created_at,
}

// ============================================================
// 5. 版本管理 (DAG 版本链)
// ============================================================

/**
 * 版本生成状态
 *
 * 状态机:
 *   PENDING ─→ SUCCESS
 *          ↘ FAILED
 *          ↘ ROLLED_BACK (被回退操作的源版本标记)
 * 一次项目可能触发多次生成 → 多条版本记录
 */
enum VersionStatus {
    PENDING     = 0,
    SUCCESS     = 1,
    FAILED      = 2,
    ROLLED_BACK = 3,
}

/**
 * 版本条目 (版本链的一个节点)
 *
 * 通过 parent_version 字段形成有向无环图 (DAG):
 *   v1 (root, parent_version = null)
 *    ├── v2 (parent_version = "v1", success)
 *    │    ├── v3 (parent_version = "v2", failed → auto_rollback)
 *    │    └── v4 (parent_version = "v2", success, 从 v2 分支)
 *    └── v5 (parent_version = "v1", success, 从 v1 另起分支)
 *
 * 对应数据库 versions 表
 */
struct VersionEntry {
    1: required string        version_id,
    2: required string        version_tag,       // v1, v2, v3... 语义化版本标签
    3: optional string        parent_version,    // 父版本标签, NULL 表示根版本 (v1)
    4: required VersionStatus status,
    5: optional string        error_log,         // 失败时 JSON 格式错误详情
    6: optional i32           token_usage,       // 本次生成 LLM token 消耗
    7: required i64           created_at,
    8: optional i32           code_length,       // 生成代码字符数
}

/**
 * 版本链完整响应
 *
 * 返回项目的所有版本按时间序排列,
 * current_version 指向 projects.current_version 对应版本
 */
struct VersionListResponse {
    1: required string             project_id,
    2: required string             current_version,   // 当前有效版本标签
    3: required list<VersionEntry> versions,
}

/**
 * 版本回退请求
 *
 * 代码级别回退 (非对话级别):
 *   - projects.current_version 更新为目标版本
 *   - 对话记录 (sessions) 全量保留
 *   - 中间版本不删除, 版本链完整保留
 */
struct RollbackRequest {
    1: required string project_id,
    2: required string target_version,    // 目标版本标签, 如 "v1"
}

/**
 * 版本回退响应
 */
struct RollbackResponse {
    1: required string project_id,
    2: required string from_version,      // 回退前的当前版本
    3: required string to_version,        // 回退到的目标版本
    4: required string status,            // "rolled_back"
}

/**
 * 代码内容查询响应
 *
 * 按版本 ID 获取该版本生成的完整代码内容
 */
struct CodeContentResponse {
    1: required string project_id,
    2: required string version_id,
    3: required string version_tag,
    4: required string code_content,      // 完整 D3.js HTML 代码
    5: required i64    created_at,
}

// ============================================================
// 6. 项目生命周期请求/响应
// ============================================================

/**
 * 创建项目请求
 *
 * 用户输入自然语言描述 + 可选槽位预填,
 * 服务端启动完整编排流程
 */
struct CreateProjectRequest {
    1: required string        prompt,        // 用户自然语言描述, 如 "展示 Dijkstra 算法流程"
    2: optional ProjectSlots  slots,         // 可选预填槽位, 减少追问轮次
}

/**
 * 创建项目响应
 *
 * 服务端启动编排后返回, status 为 PENDING 或 RUNNING,
 * 前端应连接 stream_url 通过 SSE 接收进度
 */
struct CreateProjectResponse {
    1: required string        project_id,
    2: required string        title,         // 从 prompt 中提取或 LLM 生成
    3: required ProjectStatus status,
    4: required string        stream_url,    // SSE 流地址, 前端 EventSource 连接
}

/**
 * 项目列表查询请求
 */
struct ProjectListRequest {
    1: optional string cursor,               // 游标分页
    2: optional i32    limit = 20,
}

/**
 * 项目列表查询响应
 */
struct ProjectListResponse {
    1: required list<ProjectSummary> projects,
    2: required bool                 has_more,
    3: optional string               next_cursor,
}

/**
 * 更新项目请求 (仅支持元信息修改, 不触发重新生成)
 */
struct UpdateProjectRequest {
    1: required string project_id,
    2: optional string title,                // 重命名
    3: optional bool   is_archived,          // 归档/取消归档
}

// ============================================================
// 7. 槽位填充交互
// ============================================================

/**
 * 槽位提交请求
 *
 * 用户收到 SLOT_FILL_NEEDED 事件后,
 * 通过此接口提交答案, answer 用 map 简化客户端解析
 */
struct SlotSubmitRequest {
    1: required string             project_id,
    2: required map<string,string> answers,   // key=槽位名, value=用户答案
}

/**
 * 缺失槽位查询响应
 *
 * 查询当前项目还有哪些槽位未填充,
 * 返回最多 3 个高优先级槽位 (与追问策略一致)
 */
struct SlotMissingResponse {
    1: required string               project_id,
    2: required list<SlotFillPrompt> missing_slots,  // 最多 3 个
}

// ============================================================
// 8. 对话记录
// ============================================================

/**
 * 对话消息 (对应 sessions 表一行)
 *
 * slot_context: JSONB 快照, 记录该轮对话时的槽位状态,
 * 供 Eino Memory Manager 读取完整上下文
 */
struct SessionMessage {
    1: required string session_id,
    2: required string project_id,
    3: required string role,             // "user" | "assistant" | "system"
    4: required string content,
    5: optional string slot_context,     // JSON 序列化的槽位快照
    6: required i64    timestamp,
}

/**
 * 对话历史响应
 *
 * 按时间正序排列, 支持游标分页
 */
struct ConversationListResponse {
    1: required string                project_id,
    2: required list<SessionMessage>  messages,
    3: optional string                next_cursor,
    4: required bool                  has_more,
}

// ============================================================
// 9. API Key 管理
// ============================================================

/**
 * API Key 校验请求
 *
 * 用户自行接入的 LLM Key, 校验连通性后加密存储
 */
struct ValidateAPIKeyRequest {
    1: required string api_key,          // 用户原始 Key
    2: required string provider,         // "openai" | "anthropic" | "ark" | "gemini"
    3: optional string base_url,         // 自定义 API 端点, 留空用默认
}

/**
 * API Key 校验响应
 *
 * valid = true  时: model 为实际可用模型名, provider 回显
 * valid = false 时: error_code + error_message 说明失败原因
 */
struct ValidateAPIKeyResponse {
    1: required bool   valid,
    2: optional string provider,
    3: optional string model,             // 实际可用模型, 如 "gpt-4o"
    4: optional string error_code,        // "invalid_api_key" | "network_error" | "quota_exceeded"
    5: optional string error_message,
}

/**
 * 用户 Token 用量统计
 *
 * 汇总所有项目的 token 消耗, 用于用量展示
 */
struct TokenUsageReport {
    1: required i32 total_tokens,           // 累计总 token 消耗
    2: required i32 project_count,          // 生成过的项目总数
    3: optional i32 monthly_tokens,         // 当月 token 消耗
    4: optional string monthly_limit,       // 月度限额, 未设限为 "unlimited"
}