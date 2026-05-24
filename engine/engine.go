package engine

import (
	"context"
	"fmt"
	"time"

	types "btoms/kitex_gen/ttoms/types"

	"github.com/google/uuid"
)

// Engine 项目创建引擎，包含 REACT agent + 多阶段 Pipeline + 事件广播
type Engine struct {
	eventBus *EventBus
	model    ChatModel
}

// NewEngine 创建引擎实例
func NewEngine(model ChatModel) *Engine {
	return &Engine{
		eventBus: NewEventBus(),
		model:    model,
	}
}

// EventBus 暴露给外部 (用于 SSE handler 订阅)
func (e *Engine) EventBus() *EventBus {
	return e.eventBus
}

// CreateAndRun 创建项目并异步启动流水线执行
func (e *Engine) CreateAndRun(ctx context.Context, prompt string, slots *types.ProjectSlots) (*types.CreateProjectResponse, error) {
	projectID := uuid.New().String()

	title := extractTitle(prompt)

	resp := &types.CreateProjectResponse{
		ProjectId: projectID,
		Title:     title,
		Status:    types.ProjectStatus_PENDING,
		StreamUrl: fmt.Sprintf("/api/project/%s/stream", projectID),
	}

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

	pipeline := NewPipeline(projectID, e.eventBus, react)

	go func() {
		defer e.eventBus.Unsubscribe(projectID)
		time.Sleep(100 * time.Millisecond) // 给调用方时间订阅事件
		bgCtx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()
		pipeline.Run(bgCtx, prompt)
	}()

	return resp, nil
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
