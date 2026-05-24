namespace go ttoms.common
namespace py ttoms.common

/**
 * 统一错误码定义
 *
 * 编码规则:
 *   0      : 成功
 *   1xxx   : 客户端错误 (参数 / 鉴权 / 权限 / 限流)
 *   2xxx   : 业务错误 (额度 / 状态冲突 / 资源不存在)
 *   5xxx   : 服务端错误 (LLM / Pipeline / 存储)
 */
enum ErrorCode {
    // —— 成功 ——
    OK                       = 0,

    // —— 1xxx 客户端错误 ——
    INVALID_PARAM            = 1001,   // 参数格式错误或缺失
    UNAUTHORIZED             = 1002,   // 未登录 / token 无效
    FORBIDDEN                = 1003,   // 已登录但无权限访问该资源
    RATE_LIMITED             = 1004,   // 触发限流

    // —— 2xxx 业务错误 ——
    PROJECT_NOT_FOUND        = 2001,   // 项目不存在或已删除
    INSUFFICIENT_CREDITS     = 2002,   // 用户额度不足
    PROJECT_STATE_CONFLICT   = 2003,   // 状态机非法转换
    SLOT_VALIDATION_FAILED   = 2004,   // 槽位字段校验失败 (越界 / 非法枚举)
    PROMPT_TOO_LONG          = 2005,   // prompt 超出长度上限

    // —— 5xxx 服务端错误 ——
    INTERNAL_ERROR           = 5000,   // 未分类内部错误
    LLM_CALL_FAILED          = 5001,   // 大模型调用失败 (超时 / 配额 / provider 异常)
    PIPELINE_EXECUTION_ERROR = 5002,   // Eino 编排执行失败
    STORAGE_ERROR            = 5003,   // 数据库 / 对象存储异常
}

/**
 * 通用响应基础结构 (所有 RPC 响应都内嵌一个 BaseResp)
 *
 * 设计原则:
 *   - HTTP 状态码反映传输层结果 (200/4xx/5xx)
 *   - BaseResp 反映业务层结果, 即使 HTTP 200 也可能业务失败
 */
struct BaseResp {
    1: required ErrorCode code,
    2: required string    message,
    3: optional string    trace_id,    // 链路追踪 ID, 用于排障
}

/**
 * 分页请求 (Cursor-based)
 *
 * 为什么用 cursor 而不是 offset:
 *   - 数据量大时 OFFSET N 会全表扫描
 *   - 列表频繁新增时 offset 会重复/遗漏数据
 */
struct PageRequest {
    1: optional string cursor,         // 分页游标, 首次请求传空
    2: optional i32    limit = 20,     // 每页条数, 默认 20, 最大 100
}

/**
 * 分页响应通用字段
 */
struct PageResponse {
    1: required bool   has_more,
    2: optional string next_cursor,    // 下一页游标, 无下一页时为空
    3: optional i64    total_count,    // 总数 (可选, 大表可省略)
}