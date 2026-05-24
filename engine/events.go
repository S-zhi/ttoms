package engine

import (
	"sync"
	"time"

	types "btoms/kitex_gen/ttoms/types"
)

// StageName 表示流水线中的一个阶段
type StageName string

const (
	StageInit       StageName = "init"
	StageUnderstand StageName = "understand"
	StageDefine     StageName = "define"
	StageLayout     StageName = "layout"
	StageCode       StageName = "code"
	StageCheck      StageName = "check"
)

// StepEvent 描述 REACT 循环中的单步事件（思考/调用工具/观察结果）
type StepEvent struct {
	AgentName  string
	StepID     string
	Phase      string // "thought" / "tool_call" / "observation"
	Content    string // 人类可读的描述
	ToolName   string // 工具名 (仅 tool_call phase)
	ToolInput  string // 工具输入 (仅 tool_call phase)
	ToolOutput string // 工具输出 (仅 observation phase)
	Timestamp  int64
}

// PipelineEvent 描述流水线阶段转换事件
type PipelineEvent struct {
	ProjectID    string
	Stage        StageName
	Status       types.AgentStatus
	Message      string
	AgentStep    *types.AgentStep
	Timestamp    int64
	Error        error
}

// EventBus 广播引擎内部事件给所有订阅者
type EventBus struct {
	mu          sync.RWMutex
	subscribers map[string]chan PipelineEvent
	stepChs     map[string]chan StepEvent
}

func NewEventBus() *EventBus {
	return &EventBus{
		subscribers: make(map[string]chan PipelineEvent),
		stepChs:     make(map[string]chan StepEvent),
	}
}

// Subscribe 订阅项目的流水线事件
func (eb *EventBus) Subscribe(projectID string) <-chan PipelineEvent {
	eb.mu.Lock()
	defer eb.mu.Unlock()
	ch := make(chan PipelineEvent, 64)
	eb.subscribers[projectID] = ch
	return ch
}

// SubscribeSteps 订阅项目的 REACT 步骤事件
func (eb *EventBus) SubscribeSteps(projectID string) <-chan StepEvent {
	eb.mu.Lock()
	defer eb.mu.Unlock()
	ch := make(chan StepEvent, 64)
	eb.stepChs[projectID] = ch
	return ch
}

// Unsubscribe 取消订阅
func (eb *EventBus) Unsubscribe(projectID string) {
	eb.mu.Lock()
	defer eb.mu.Unlock()
	if ch, ok := eb.subscribers[projectID]; ok {
		close(ch)
		delete(eb.subscribers, projectID)
	}
	if ch, ok := eb.stepChs[projectID]; ok {
		close(ch)
		delete(eb.stepChs, projectID)
	}
}

// Emit 发送流水线事件
func (eb *EventBus) Emit(event PipelineEvent) {
	eb.mu.RLock()
	defer eb.mu.RUnlock()
	if ch, ok := eb.subscribers[event.ProjectID]; ok {
		select {
		case ch <- event:
		default:
		}
	}
}

// EmitStep 发送 REACT 步骤事件
func (eb *EventBus) EmitStep(projectID string, ev StepEvent) {
	eb.mu.RLock()
	defer eb.mu.RUnlock()
	if ch, ok := eb.stepChs[projectID]; ok {
		select {
		case ch <- ev:
		default:
		}
	}
}

// ToSSEEvent 将 PipelineEvent 转为 SSE 协议事件
func ToSSEEvent(ev PipelineEvent) *types.SSEEvent {
	now := time.Now().Unix()
	sse := &types.SSEEvent{
		Type:      types.SSEEventType_PROJECT_STARTED,
		ProjectId: ev.ProjectID,
		Timestamp: now,
	}

	switch ev.Stage {
	case StageInit:
		sse.Type = types.SSEEventType_PROJECT_STARTED
	case StageUnderstand, StageDefine, StageLayout, StageCode, StageCheck:
		switch ev.Status {
		case types.AgentStatus_AGENT_RUNNING:
			sse.Type = types.SSEEventType_AGENT_STARTED
		case types.AgentStatus_AGENT_SUCCEEDED:
			sse.Type = types.SSEEventType_AGENT_COMPLETED
		case types.AgentStatus_AGENT_FAILED:
			sse.Type = types.SSEEventType_AGENT_FAILED
		}
	}

	if ev.AgentStep != nil {
		sse.AgentStep = ev.AgentStep
	}

	return sse
}

// ToStepSSEEvent 将 StepEvent 转为 SSE 事件
func StepToSSEEvent(projectID string, ev StepEvent) *types.SSEEvent {
	now := time.Now().Unix()
	return &types.SSEEvent{
		Type:      types.SSEEventType_AGENT_PROGRESS,
		ProjectId: projectID,
		Timestamp: now,
		DeltaText: stringPtr(formatStepEvent(ev)),
	}
}

func stringPtr(s string) *string { return &s }

func formatStepEvent(ev StepEvent) string {
	switch ev.Phase {
	case "thought":
		return "[思考] " + ev.Content
	case "tool_call":
		return "[调用工具] " + ev.ToolName + ": " + ev.Content
	case "observation":
		return "[工具返回] " + ev.Content
	default:
		return ev.Content
	}
}
