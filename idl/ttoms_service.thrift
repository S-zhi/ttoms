namespace go ttoms.service
namespace py ttoms.service
namespace java com.ttoms.idl

include "common.thrift"
include "types.thrift"

/**
 * Btoms 多智能体编排服务
 *
 * 服务定位:
 *   基于 Go + Eino 多智能体编排框架，接收用户自然语言描述，
 *   经过槽位填充 → 上下文管理 → 多智能体编排 → SSE 流式推送，
 *   最终输出可交互的 D3.js 算法演示页面。
 *
 * 设计原则:
 *   1. 读操作幂等, 写操作友好 (重试安全)
 *   2. 所有非长连接接口必有 common.BaseResp 错误返回路径
 *   3. 长连接接口 (SSE) 不在 IDL 定义, 由 HTTP gateway 直接处理
 *   4. 分页统一使用 cursor-based 模式
 */
service TtomsService {

    // ========================================================
    // 一、项目管理
    // ========================================================

    /**
     * 创建项目并启动多智能体编排
     *
     * 流程:
     *   1. 验证必填槽位完整性
     *   2. 计算 prompt_hash, 查缓存
     *   3. 命中缓存 → 直接返回 SUCCEEDED
     *   4. 未命中 → 写入 DB, 启动 Eino Graph, 返回 stream_url
     *
     * HTTP 映射: POST /api/project/create
     */
    types.CreateProjectResponse CreateProject(
        1: types.CreateProjectRequest req
    ) throws (
        1: common.BaseResp error,
    ),

    /**
     * 查询项目详情
     *
     * 包含完整槽位信息、编排结果、版本号
     *
     * HTTP 映射: GET /api/project/{project_id}
     */
    types.ProjectDetail GetProject(
        1: string project_id,
    ) throws (
        1: common.BaseResp error,
    ),

    /**
     * 查询项目列表
     *
     * 按创建时间倒序, 支持游标分页
     *
     * HTTP 映射: GET /api/projects
     */
    types.ProjectListResponse ListProjects(
        1: types.ProjectListRequest req,
    ) throws (
        1: common.BaseResp error,
    ),

    /**
     * 更新项目元信息 (重命名 / 归档)
     *
     * 不触发重新生成, 仅修改 projects 表字段
     *
     * HTTP 映射: PATCH /api/project/{project_id}
     */
    void UpdateProject(
        1: types.UpdateProjectRequest req,
    ) throws (
        1: common.BaseResp error,
    ),

    /**
     * 删除项目 (软删除)
     *
     * 相关版本记录、对话历史同步标记删除
     *
     * HTTP 映射: DELETE /api/project/{project_id}
     */
    void DeleteProject(
        1: string project_id,
    ) throws (
        1: common.BaseResp error,
    ),

    // ========================================================
    // 二、槽位填充
    // ========================================================

    /**
     * 查询当前项目缺失的槽位
     *
     * 返回最多 3 个高优先级空缺槽位, 与前端追问策略一致:
     * 用户回答后立即继续流程, 不阻塞等待所有槽位
     *
     * HTTP 映射: GET /api/project/{project_id}/slots/missing
     */
    types.SlotMissingResponse GetMissingSlots(
        1: string project_id,
    ) throws (
        1: common.BaseResp error,
    ),

    /**
     * 提交槽位答案
     *
     * 用户收到 SLOT_FILL_NEEDED 事件后,
     * 通过此接口提交回答, 服务端检查是否仍有缺失槽位
     *
     * HTTP 映射: POST /api/project/{project_id}/slots/submit
     */
    types.SlotMissingResponse SubmitSlots(
        1: types.SlotSubmitRequest req,
    ) throws (
        1: common.BaseResp error,
    ),

    // ========================================================
    // 三、版本管理 (DAG 版本链)
    // ========================================================

    /**
     * 查询项目的版本列表
     *
     * 按创建时间正序返回完整版本链,
     * current_version 指示当前有效版本
     *
     * HTTP 映射: GET /api/project/{project_id}/versions
     */
    types.VersionListResponse ListVersions(
        1: string project_id,
    ) throws (
        1: common.BaseResp error,
    ),

    /**
     * 代码级别版本回退
     *
     * 行为:
     *   - projects.current_version → target_version
     *   - 对话记录全部保留
     *   - 版本链不删除中间版本
     *
     * HTTP 映射: POST /api/project/{project_id}/rollback
     */
    types.RollbackResponse RollbackVersion(
        1: types.RollbackRequest req,
    ) throws (
        1: common.BaseResp error,
    ),

    /**
     * 按版本 ID 获取代码内容
     *
     * 获取某版本的完整 D3.js HTML 生成代码,
     * 用于版本对比或重新渲染
     *
     * HTTP 映射: GET /api/project/{project_id}/versions/{version_id}
     */
    types.CodeContentResponse GetVersionCode(
        1: string project_id,
        2: string version_id,
    ) throws (
        1: common.BaseResp error,
    ),

    // ========================================================
    // 四、对话历史
    // ========================================================

    /**
     * 查询项目的对话历史
     *
     * 包含 user / assistant / system 三类角色消息,
     * 每条消息携带彼时槽位快照 (slot_context),
     * 供 Eino Memory Manager 重建上下文
     *
     * HTTP 映射: GET /api/project/{project_id}/conversation
     */
    types.ConversationListResponse GetConversation(
        1: string project_id,
        2: optional string cursor,
    ) throws (
        1: common.BaseResp error,
    ),

    // ========================================================
    // 五、用户 & API Key 管理
    // ========================================================

    /**
     * 查询当前用户信息
     *
     * 包含积分余额、注册信息等
     *
     * HTTP 映射: GET /api/user/profile
     */
    types.UserInfo GetUserProfile() throws (
        1: common.BaseResp error,
    ),

    /**
     * 查询当前用户的 BYOK 配置
     *
     * api_key 永远以掩码形式返回 (sk-***xxxx),
     * 完整 Key 不可见
     *
     * HTTP 映射: GET /api/user/byok
     */
    types.BYOKConfig GetBYOKConfig() throws (
        1: common.BaseResp error,
    ),

    /**
     * 更新 BYOK 配置
     *
     * API Key 由后端 AES-256-GCM 加密后存储,
     * 前端无感知
     *
     * HTTP 映射: PUT /api/user/byok
     */
    void UpdateBYOKConfig(
        1: types.BYOKConfig config,
    ) throws (
        1: common.BaseResp error,
    ),

    /**
     * 校验 API Key (调用前先验证连通性)
     *
     * 使用传入 Key 调用 LLM /v1/models 端点,
     * 验证其有效性和可用模型列表
     *
     * HTTP 映射: POST /api/llm/validate
     */
    types.ValidateAPIKeyResponse ValidateAPIKey(
        1: types.ValidateAPIKeyRequest req,
    ) throws (
        1: common.BaseResp error,
    ),

    // ========================================================
    // 六、Token 用量
    // ========================================================

    /**
     * 查询当前用户的 Token 用量汇总
     *
     * 包含累计总量、当月消耗、月度限额,
     * 用于项目详情页和用户设置页展示
     *
     * HTTP 映射: GET /api/user/token-usage
     */
    types.TokenUsageReport GetTokenUsage() throws (
        1: common.BaseResp error,
    ),
}
