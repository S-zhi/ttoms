package engine

import (
	"context"
	"fmt"
	"strings"
)

// ChatModel 对话模型接口，对应 Eino 的 model.ChatModel。
// 用户可替换为 openai.NewChatModel / ark.NewChatModel 等实现。
type ChatModel interface {
	Generate(ctx context.Context, messages []Message) (*ModelResponse, error)
	Stream(ctx context.Context, messages []Message) (<-chan *StreamChunk, error)
}

// Message 对应 Eino schema.Message
type Message struct {
	Role       string     // "system" / "user" / "assistant" / "tool"
	Content    string
	ToolCalls  []ToolCall // 仅 assistant 角色携带
	ToolCallID string     // 仅 tool 角色携带
}

// ModelResponse LLM 响应
type ModelResponse struct {
	Content   string
	ToolCalls []ToolCall
}

// StreamChunk 流式输出块
type StreamChunk struct {
	Content string
	Done    bool
}

// ============================================================
// REACT Agent
// ============================================================

// ReActAgentConfig 配置 REACT agent
type ReActAgentConfig struct {
	Model      ChatModel
	Tools      []Tool
	SystemMsg  string
	MaxSteps   int
	ProjectID  string
	EventBus   *EventBus
}

// ReActAgent 实现 Reasoning + Acting 循环
type ReActAgent struct {
	model     ChatModel
	tools     map[string]Tool
	systemMsg string
	maxSteps  int
	projectID string
	eventBus  *EventBus
	stepCount int
}

func NewReActAgent(cfg ReActAgentConfig) *ReActAgent {
	toolMap := make(map[string]Tool, len(cfg.Tools))
	for _, t := range cfg.Tools {
		toolMap[t.Name()] = t
	}
	maxSteps := cfg.MaxSteps
	if maxSteps <= 0 {
		maxSteps = 10
	}
	return &ReActAgent{
		model:     cfg.Model,
		tools:     toolMap,
		systemMsg: cfg.SystemMsg,
		maxSteps:  maxSteps,
		projectID: cfg.ProjectID,
		eventBus:  cfg.EventBus,
	}
}

// Run 执行 REACT 循环，返回最终答案
func (r *ReActAgent) Run(ctx context.Context, userInput string) (string, error) {
	messages := []Message{
		{Role: "system", Content: r.buildSystemPrompt()},
		{Role: "user", Content: userInput},
	}

	for r.stepCount < r.maxSteps {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		default:
		}

		r.stepCount++

		resp, err := r.model.Generate(ctx, messages)
		if err != nil {
			r.emitThought(fmt.Sprintf("LLM 调用失败: %v", err))
			return "", fmt.Errorf("model generate: %w", err)
		}

		if len(resp.ToolCalls) == 0 {
			return resp.Content, nil
		}

		for _, tc := range resp.ToolCalls {
			tool, ok := r.tools[tc.Name]
			if !ok {
				r.emitThought(fmt.Sprintf("未知工具 %s，已跳过", tc.Name))
				messages = append(messages, Message{
					Role:    "tool",
					Content: fmt.Sprintf("error: unknown tool %s", tc.Name),
				})
				continue
			}

			r.emitToolCall(tc.Name, tc.Input)
			result, err := tool.Run(ctx, tc.Input)
			if err != nil {
				r.emitObservation(fmt.Sprintf("工具 %s 执行失败: %v", tc.Name, err))
				result = fmt.Sprintf("error: %v", err)
			} else {
				r.emitObservation(fmt.Sprintf("工具 %s 执行完成:\n%s", tc.Name, truncate(result, 200)))
			}

			messages = append(messages,
				Message{Role: "assistant", ToolCalls: resp.ToolCalls},
				Message{Role: "tool", Content: result, ToolCallID: tc.ID},
			)
		}
	}

	return "", fmt.Errorf("agent 达到最大步数限制 (%d)", r.maxSteps)
}

func (r *ReActAgent) buildSystemPrompt() string {
	b := &strings.Builder{}
	b.WriteString(r.systemMsg)
	return b.String()
}

func (r *ReActAgent) emitThought(content string) {
	if r.eventBus == nil {
		return
	}
	r.eventBus.EmitStep(r.projectID, StepEvent{
		AgentName: "react_agent",
		StepID:    fmt.Sprintf("step_%d", r.stepCount),
		Phase:     "thought",
		Content:   content,
		Timestamp: 0,
	})
}

func (r *ReActAgent) emitToolCall(toolName, input string) {
	if r.eventBus == nil {
		return
	}
	r.eventBus.EmitStep(r.projectID, StepEvent{
		AgentName: "react_agent",
		StepID:    fmt.Sprintf("step_%d", r.stepCount),
		Phase:     "tool_call",
		Content:   fmt.Sprintf("正在调用 %s...", toolName),
		ToolName:  toolName,
		ToolInput: truncate(input, 100),
		Timestamp: 0,
	})
}

func (r *ReActAgent) emitObservation(content string) {
	if r.eventBus == nil {
		return
	}
	r.eventBus.EmitStep(r.projectID, StepEvent{
		AgentName: "react_agent",
		StepID:    fmt.Sprintf("step_%d", r.stepCount),
		Phase:     "observation",
		Content:   content,
		Timestamp: 0,
	})
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}
