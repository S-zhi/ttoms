package engine

import (
	"context"
	"fmt"
	"strings"
	"time"

	types "btoms/kitex_gen/ttoms/types"

	"github.com/google/uuid"
)

type ProjectRecord struct {
	ProjectID   string
	Title       string
	Status      types.ProjectStatus
	Prompt      string
	Slots       *types.ProjectSlots
	CreatedAt   int64
	CompletedAt *int64
	ErrorMsg    string
	ResultURL   string
	ShareURL    string
	TotalSteps  int32
	DurationMs  int32
	Credits     int32
	Archived    bool
	Versions    []*types.VersionEntry
	CurVersion  string
	OwnerID     string
}

type VersionCodeRecord struct {
	VersionID   string
	VersionTag  string
	CodeContent string
	CreatedAt   int64
}

type Engine struct {
	eventBus  *EventBus
	model     ChatModel
	store     *Store
	pipelines map[string]*Pipeline
}

func NewEngine(model ChatModel, store *Store) *Engine {
	return &Engine{
		eventBus:  NewEventBus(),
		model:     model,
		store:     store,
		pipelines: make(map[string]*Pipeline),
	}
}

func (e *Engine) SubmitUserConfig(projectID string, config map[string]interface{}) error {
	if p, ok := e.pipelines[projectID]; ok {
		p.SubmitConfig(config)
		delete(e.pipelines, projectID)
		return nil
	}
	return fmt.Errorf("project not found or already completed: %s", projectID)
}

func (e *Engine) EventBus() *EventBus {
	return e.eventBus
}

func (e *Engine) CreateAndRun(ctx context.Context, prompt string, slots *types.ProjectSlots, ownerID string, deepThink bool) (*types.CreateProjectResponse, error) {
	projectID := uuid.New().String()

	title := extractTitle(prompt)
	now := time.Now().Unix()

	rec := &ProjectRecord{
		ProjectID: projectID,
		Title:     title,
		Status:    types.ProjectStatus_PENDING,
		Prompt:    prompt,
		Slots:     slots,
		CreatedAt: now,
		OwnerID:   ownerID,
	}
	if err := e.store.CreateProject(rec); err != nil {
		return nil, fmt.Errorf("create project: %w", err)
	}

	resp := &types.CreateProjectResponse{
		ProjectId: projectID,
		Title:     title,
		Status:    types.ProjectStatus_PENDING,
		StreamUrl: fmt.Sprintf("/api/project/%s/stream", projectID),
	}

	if err := e.store.UpdateProjectStatusRunning(projectID); err != nil {
		return nil, fmt.Errorf("update status: %w", err)
	}

	if deepThink {
		go e.runSOPPipeline(projectID, prompt)
	} else {
		go e.runSimplePipeline(projectID, prompt, slots)
	}

	return resp, nil
}

func (e *Engine) runSOPPipeline(projectID, prompt string) {
	defer e.eventBus.Unsubscribe(projectID)

	bgCtx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	time.Sleep(100 * time.Millisecond)
	pipeline := NewSOPPipeline(projectID, e.eventBus, e.store, e.model)

	_, runErr := pipeline.Run(bgCtx, prompt)
	if runErr != nil {
		_ = e.store.UpdateProjectStatus(projectID, types.ProjectStatus_FAILED, runErr.Error())
	} else {
		_ = e.store.UpdateProjectStatus(projectID, types.ProjectStatus_SUCCEEDED, "")
	}
}

func (e *Engine) runSimplePipeline(projectID, prompt string, slots *types.ProjectSlots) {
	defer e.eventBus.Unsubscribe(projectID)
	defer delete(e.pipelines, projectID)

	bgCtx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	tools := buildTools(projectID, slots)
	systemMsg := `你是 BToms 算法可视化平台的智能助手。
你的任务是根据用户描述，使用工具完成以下步骤：
1. 用 analyze_prompt 分析用户意图，提取算法类型、节点数、边数等参数
2. 用 check_missing_slots 检查缺失的关键参数
3. 用 fill_default_slots 为缺失的非关键参数填充默认值
4. 用 generate_title 生成项目标题
5. 用 generate_visualization_code 生成可视化代码
6. 用 validate_code 校验代码质量
请按顺序逐步完成，每步解释你在做什么。`

	react := NewReActAgent(ReActAgentConfig{
		Model:     e.model,
		Tools:     tools,
		SystemMsg: systemMsg,
		MaxSteps:  12,
		ProjectID: projectID,
		EventBus:  e.eventBus,
	})

	pipeline := NewPipeline(projectID, e.eventBus, react, e.store, e.model)
	e.pipelines[projectID] = pipeline

	time.Sleep(100 * time.Millisecond)
	pipeline.SubmitConfig(map[string]interface{}{})
	_, runErr := pipeline.Run(bgCtx, prompt)

	if runErr != nil {
		_ = e.store.UpdateProjectStatus(projectID, types.ProjectStatus_FAILED, runErr.Error())
	} else {
		_ = e.store.UpdateProjectStatus(projectID, types.ProjectStatus_SUCCEEDED, "")
	}
}

func (e *Engine) GetProject(projectID string) (*types.ProjectDetail, error) {
	record, err := e.store.GetProject(projectID)
	if err != nil {
		return nil, err
	}

	slots := &types.ProjectSlots{}
	if record.Slots != nil {
		slots = record.Slots
	}

	detail := &types.ProjectDetail{
		ProjectId: record.ProjectID,
		Title:     record.Title,
		Status:    record.Status,
		Prompt:    record.Prompt,
		Slots:     slots,
		CreatedAt: record.CreatedAt,
	}
	if record.CompletedAt != nil {
		detail.CompletedAt = record.CompletedAt
	}
	if record.ErrorMsg != "" {
		detail.ErrorMessage = &record.ErrorMsg
	}
	if record.ResultURL != "" {
		detail.ResultUrl = &record.ResultURL
	}
	if record.ShareURL != "" {
		detail.ShareUrl = &record.ShareURL
	}
	if record.TotalSteps > 0 {
		detail.TotalSteps = &record.TotalSteps
	}
	if record.DurationMs > 0 {
		detail.DurationMs = &record.DurationMs
	}
	if record.Credits > 0 {
		detail.CreditsConsumed = &record.Credits
	}
	return detail, nil
}

func buildTools(projectID string, slots *types.ProjectSlots) []Tool {
	tools := []Tool{
		&AnalyzePromptTool{},
		&FillSlotsTool{},
		&GenerateTitleTool{},
		&GenerateCodeTool{},
		&ValidateCodeTool{},
	}

	slotMap := make(map[string]interface{})
	if slots != nil {
		if slots.AlgorithmType != nil {
			slotMap["algorithm_type"] = *slots.AlgorithmType
		}
		if slots.DataChannelCount != nil {
			slotMap["data_channel_count"] = *slots.DataChannelCount
		}
		if slots.ProcessingStageCount != nil {
			slotMap["processing_stage_count"] = *slots.ProcessingStageCount
		}
		if slots.LayoutStrategy != nil {
			slotMap["layout_strategy"] = *slots.LayoutStrategy
		}
		if slots.VisualTheme != nil {
			slotMap["visual_theme"] = *slots.VisualTheme
		}
	}

	tools = append(tools, &CheckSlotsTool{projectID: projectID, slots: slotMap})
	return tools
}

func extractTitle(prompt string) string {
	t := &GenerateTitleTool{}
	title, _ := t.Run(context.Background(), prompt)
	return title
}

func (e *Engine) ListProjects(req *types.ProjectListRequest, ownerID string) (*types.ProjectListResponse, error) {
	limit := req.GetLimit()
	if limit <= 0 {
		limit = 20
	}

	records, hasMore, nextCursor, err := e.store.ListProjects(false, ownerID, req.GetCursor(), limit)
	if err != nil {
		return nil, err
	}

	var summaries []*types.ProjectSummary
	for _, rec := range records {
		summary := &types.ProjectSummary{
			ProjectId: rec.ProjectID,
			Title:     rec.Title,
			Status:    rec.Status,
			CreatedAt: rec.CreatedAt,
		}
		if rec.CompletedAt != nil {
			summary.CompletedAt = rec.CompletedAt
		}
		if rec.Slots != nil && rec.Slots.AlgorithmType != nil {
			summary.AlgorithmType = rec.Slots.AlgorithmType
		}
		if rec.Credits > 0 {
			summary.CreditsConsumed = &rec.Credits
		}
		summaries = append(summaries, summary)
	}

	return &types.ProjectListResponse{
		Projects:   summaries,
		HasMore:    hasMore,
		NextCursor: nextCursor,
	}, nil
}

func (e *Engine) UpdateProject(req *types.UpdateProjectRequest) error {
	return e.store.UpdateProjectMeta(req.GetProjectId(), req.Title, req.IsArchived)
}

func (e *Engine) DeleteProject(projectID string) error {
	return e.store.DeleteProject(projectID)
}

func (e *Engine) ModifyProject(ctx context.Context, projectID, instruction, ownerID string) error {
	rec, err := e.store.GetProject(projectID)
	if err != nil {
		return fmt.Errorf("get project: %w", err)
	}
	if rec.OwnerID != "" && rec.OwnerID != ownerID {
		return fmt.Errorf("permission denied")
	}

	versions, curVer, err := e.store.ListVersions(projectID)
	if err != nil {
		return fmt.Errorf("list versions: %w", err)
	}

	var latestCode string
	var latestVerID string
	for _, v := range versions {
		if v.VersionTag == curVer {
			vc, codeErr := e.store.GetVersionCode(v.VersionId)
			if codeErr == nil && vc != nil {
				latestCode = vc.CodeContent
				latestVerID = v.VersionId
			}
			break
		}
	}
	if latestCode == "" && len(versions) > 0 {
		last := versions[len(versions)-1]
		vc, codeErr := e.store.GetVersionCode(last.VersionId)
		if codeErr == nil && vc != nil {
			latestCode = vc.CodeContent
			latestVerID = last.VersionId
		}
	}
	if latestCode == "" {
		return fmt.Errorf("no code found for project")
	}

	verNum := len(versions) + 1
	newTag := fmt.Sprintf("v%d", verNum)
	newVerID := fmt.Sprintf("%s_%s", projectID, newTag)

	_ = e.store.UpdateProjectStatusRunning(projectID)

	e.eventBus.ResetBuffer(projectID)

	go func() {
		defer e.eventBus.Unsubscribe(projectID)
		defer e.eventBus.ResetBuffer(projectID)

		bgCtx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()

		time.Sleep(200 * time.Millisecond)

		emitModify := func(status types.AgentStatus, msg string) {
			now := time.Now().Unix()
			step := &types.AgentStep{
				StepId:    fmt.Sprintf("%s_step", StageModify),
				AgentName: string(StageModify),
				Status:    status,
				Summary:   &msg,
			}
			if status == types.AgentStatus_AGENT_RUNNING {
				step.StartedAt = &now
			}
			if status == types.AgentStatus_AGENT_SUCCEEDED || status == types.AgentStatus_AGENT_FAILED {
				step.FinishedAt = &now
			}
			e.eventBus.Emit(PipelineEvent{
				ProjectID: projectID,
				Stage:     StageModify,
				Status:    status,
				Message:   msg,
				AgentStep: step,
				Timestamp: now,
			})
		}

		emitModify(types.AgentStatus_AGENT_RUNNING, "正在分析修改指令...")

		modifiedCode, modErr := e.modifyCode(bgCtx, latestCode, instruction)

		if modErr != nil {
			emitModify(types.AgentStatus_AGENT_FAILED, modErr.Error())
			_ = e.store.UpdateProjectStatus(projectID, types.ProjectStatus_FAILED, modErr.Error())
			return
		}

		if saveErr := e.store.SaveVersionCode(newVerID, newTag, modifiedCode); saveErr != nil {
			emitModify(types.AgentStatus_AGENT_FAILED, "保存代码失败: "+saveErr.Error())
			_ = e.store.UpdateProjectStatus(projectID, types.ProjectStatus_FAILED, saveErr.Error())
			return
		}
		_ = e.store.UpdateVersionStatusByID(newVerID, 2)

		if setErr := e.store.UpdateCurVersion(projectID, newTag); setErr != nil {
			emitModify(types.AgentStatus_AGENT_FAILED, "设置版本失败: "+setErr.Error())
			_ = e.store.UpdateProjectStatus(projectID, types.ProjectStatus_FAILED, setErr.Error())
			return
		}

		_ = e.store.UpdateProjectStatus(projectID, types.ProjectStatus_SUCCEEDED, "")

		emitModify(types.AgentStatus_AGENT_SUCCEEDED, "代码修改完成 ("+newTag+")")

		_ = latestVerID
		_ = rec
	}()

	return nil
}

func (e *Engine) modifyCode(ctx context.Context, existingCode, instruction string) (string, error) {
	systemPrompt := `你是一个 D3.js 数据可视化专家。用户已有一个可视化 HTML 页面，现在需要你根据指令修改它。

要求：
1. 完整保留原代码结构，只修改用户要求的部分
2. 输出完整可独立运行的 HTML 文件，包含 <!DOCTYPE html> 声明
3. 保持原有的 D3.js CDN 引用、Canvas/SVG 选择、暗色主题风格
4. 如果指令模糊，做最合理的默认修改
5. 直接输出完整 HTML 代码，不要加任何解释文字或 markdown 标记
6. 保持原有动画效果和交互功能`

	messages := []Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: fmt.Sprintf("以下是当前的可视化代码：\n\n%s\n\n请根据以下指令修改代码：\n\n%s", existingCode, instruction)},
	}

	resp, err := e.model.Generate(ctx, messages)
	if err != nil {
		return "", fmt.Errorf("LLM 调用失败: %w", err)
	}

	code := resp.Content
	if code == "" {
		return "", fmt.Errorf("LLM 返回空内容")
	}

	if idx := strings.Index(code, "<!DOCTYPE html>"); idx >= 0 {
		code = code[idx:]
	} else if idx := strings.Index(code, "<!DOCTYPE HTML>"); idx >= 0 {
		code = code[idx:]
	} else if idx := strings.Index(code, "<html>"); idx >= 0 {
		code = "<!DOCTYPE html>\n" + code[idx:]
	} else {
		return "", fmt.Errorf("LLM 未返回有效的 HTML 代码")
	}

	if len(code) < 200 {
		return "", fmt.Errorf("生成的代码太短")
	}

	return code, nil
}

func (e *Engine) GetMissingSlots(projectID string) (*types.SlotMissingResponse, error) {
	rec, err := e.store.GetProject(projectID)
	if err != nil {
		return nil, err
	}

	var prompts []*types.SlotFillPrompt
	if rec.Slots == nil || rec.Slots.AlgorithmType == nil || *rec.Slots.AlgorithmType == "" {
		prompts = append(prompts, &types.SlotFillPrompt{
			SlotName:    "algorithm_type",
			Question:    "请选择算法类型",
			Suggestions: []string{"Dijkstra", "BFS", "DFS", "A*", "QuickSort", "MergeSort"},
		})
	}
	if rec.Slots == nil || rec.Slots.DataChannelCount == nil {
		prompts = append(prompts, &types.SlotFillPrompt{
			SlotName: "data_channel_count",
			Question: "请输入数据通道数量 (1-50)",
		})
	}
	if rec.Slots == nil || rec.Slots.ProcessingStageCount == nil {
		prompts = append(prompts, &types.SlotFillPrompt{
			SlotName: "processing_stage_count",
			Question: "请输入处理阶段数量 (2-30)",
		})
	}
	if len(prompts) > 3 {
		prompts = prompts[:3]
	}

	return &types.SlotMissingResponse{
		ProjectId:    projectID,
		MissingSlots: prompts,
	}, nil
}

func (e *Engine) SubmitSlots(req *types.SlotSubmitRequest) (*types.SlotMissingResponse, error) {
	rec, err := e.store.GetProject(req.GetProjectId())
	if err != nil {
		return nil, err
	}

	if rec.Slots == nil {
		rec.Slots = &types.ProjectSlots{}
	}
	for k, v := range req.GetAnswers() {
		switch k {
		case "algorithm_type":
			if v != "" {
				rec.Slots.AlgorithmType = &v
			}
		case "data_channel_count":
			var n int32
			if _, parseErr := fmt.Sscanf(v, "%d", &n); parseErr == nil && n >= 1 && n <= 50 {
				rec.Slots.DataChannelCount = &n
			}
		case "processing_stage_count":
			var n int32
			if _, parseErr := fmt.Sscanf(v, "%d", &n); parseErr == nil && n >= 2 && n <= 30 {
				rec.Slots.ProcessingStageCount = &n
			}
		case "layout_strategy":
			if v != "" {
				rec.Slots.LayoutStrategy = &v
			}
		case "start_node":
			if v != "" {
				rec.Slots.StartNode = &v
			}
		case "end_node":
			if v != "" {
				rec.Slots.EndNode = &v
			}
		case "visual_theme":
			if v != "" {
				rec.Slots.VisualTheme = &v
			}
		case "animation_speed_ms":
			var n int32
			if _, parseErr := fmt.Sscanf(v, "%d", &n); parseErr == nil && n >= 200 && n <= 3000 {
				rec.Slots.AnimationSpeedMs = &n
			}
		}
	}

	if err := e.store.UpdateSlots(req.GetProjectId(), rec.Slots); err != nil {
		return nil, err
	}

	return e.GetMissingSlots(req.GetProjectId())
}

func (e *Engine) ListVersions(projectID string) (*types.VersionListResponse, error) {
	versions, curVer, err := e.store.ListVersions(projectID)
	if err != nil {
		return nil, err
	}
	if versions == nil {
		versions = []*types.VersionEntry{}
	}

	return &types.VersionListResponse{
		ProjectId:      projectID,
		CurrentVersion: curVer,
		Versions:       versions,
	}, nil
}

func (e *Engine) RollbackVersion(req *types.RollbackRequest) (*types.RollbackResponse, error) {
	projectID := req.GetProjectId()
	targetVer := req.GetTargetVersion()

	versions, curVer, err := e.store.ListVersions(projectID)
	if err != nil {
		return nil, err
	}

	targetExists := false
	for _, ver := range versions {
		if ver.VersionTag == targetVer {
			targetExists = true
			break
		}
	}
	if !targetExists {
		return nil, fmt.Errorf("target version not found: %s", targetVer)
	}

	if err := e.store.UpdateCurVersion(projectID, targetVer); err != nil {
		return nil, err
	}

	return &types.RollbackResponse{
		ProjectId:   projectID,
		FromVersion: curVer,
		ToVersion:   targetVer,
		Status:      "rolled_back",
	}, nil
}

func (e *Engine) GetVersionCode(projectID, versionID string) (*types.CodeContentResponse, error) {
	rec, err := e.store.GetVersionCode(versionID)

	var code, tag string
	var createdAt int64
	if err == nil && rec != nil {
		code = rec.CodeContent
		tag = rec.VersionTag
		createdAt = rec.CreatedAt
	} else {
		code = "<html><body><h1>D3.js 可视化代码</h1><p>版本 " + versionID + "</p></body></html>"
		tag = "unknown"
		createdAt = time.Now().Unix()
	}

	return &types.CodeContentResponse{
		ProjectId:   projectID,
		VersionId:   versionID,
		VersionTag:  tag,
		CodeContent: code,
		CreatedAt:   createdAt,
	}, nil
}

func (e *Engine) GetConversation(projectID, cursor string) (*types.ConversationListResponse, error) {
	_, err := e.store.GetProject(projectID)
	if err != nil {
		return nil, err
	}

	msgs, hasMore, nextCursor, err := e.store.ListConversations(projectID, cursor, 20)
	if err != nil {
		return nil, err
	}

	return &types.ConversationListResponse{
		ProjectId:  projectID,
		Messages:   msgs,
		HasMore:    hasMore,
		NextCursor: nextCursor,
	}, nil
}

func (e *Engine) GetUserProfile() *types.UserInfo {
	return &types.UserInfo{
		UserId:         "user_001",
		Email:          "demo@btoms.local",
		DisplayName:    stringPtr("演示用户"),
		AvatarUrl:      stringPtr(""),
		CreditsBalance: 1000,
		CreatedAt:      time.Now().Unix(),
	}
}

func (e *Engine) GetBYOKConfig() (*types.BYOKConfig, error) {
	return e.store.GetBYOKConfig()
}

func (e *Engine) UpdateBYOKConfig(config *types.BYOKConfig) error {
	return e.store.SaveBYOKConfig(config)
}

func (e *Engine) ValidateAPIKey(req *types.ValidateAPIKeyRequest) *types.ValidateAPIKeyResponse {
	key := req.GetApiKey()
	provider := req.GetProvider()
	if key == "" || len(key) < 8 {
		return &types.ValidateAPIKeyResponse{
			Valid:        false,
			Provider:     &provider,
			ErrorCode:    stringPtr("invalid_api_key"),
			ErrorMessage: stringPtr("API Key 格式不正确"),
		}
	}
	return &types.ValidateAPIKeyResponse{
		Valid:    true,
		Provider: &provider,
		Model:    stringPtr("gpt-4o"),
	}
}

func (e *Engine) GetTokenUsage() *types.TokenUsageReport {
	totalTokens, projectCount, err := e.store.GetTokenUsage()
	if err != nil {
		totalTokens = 0
		projectCount = 0
	}

	return &types.TokenUsageReport{
		TotalTokens:   totalTokens,
		ProjectCount:  projectCount,
		MonthlyTokens: int32Ptr(totalTokens),
		MonthlyLimit:  stringPtr("unlimited"),
	}
}

func int32Ptr(v int32) *int32 { return &v }
