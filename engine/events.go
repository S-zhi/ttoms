package engine

import (
	"sync"
	"time"

	types "btoms/kitex_gen/ttoms/types"
)

type StageName string

const (
	StageInit       StageName = "init"
	StageUnderstand StageName = "understand"
	StageDefine     StageName = "define"
	StageLayout     StageName = "layout"
	StageCode       StageName = "code"
	StageCheck      StageName = "check"
	StageModify     StageName = "modify"
)

const maxBufferedEvents = 50

type StepEvent struct {
	AgentName  string
	StepID     string
	Phase      string
	Content    string
	ToolName   string
	ToolInput  string
	ToolOutput string
	Timestamp  int64
}

type PipelineEvent struct {
	ProjectID string
	Stage     StageName
	Status    types.AgentStatus
	Message   string
	AgentStep *types.AgentStep
	Timestamp int64
	Error     error
}

type projectBuffers struct {
	pipeBuf []PipelineEvent
	stepBuf []StepEvent
}

type EventBus struct {
	mu          sync.Mutex
	subscribers map[string]chan PipelineEvent
	stepChs     map[string]chan StepEvent
	buffers     map[string]*projectBuffers
}

func NewEventBus() *EventBus {
	return &EventBus{
		subscribers: make(map[string]chan PipelineEvent),
		stepChs:     make(map[string]chan StepEvent),
		buffers:     make(map[string]*projectBuffers),
	}
}

func (eb *EventBus) Subscribe(projectID string) <-chan PipelineEvent {
	eb.mu.Lock()
	defer eb.mu.Unlock()

	ch := make(chan PipelineEvent, 64)
	eb.subscribers[projectID] = ch

	if buf, ok := eb.buffers[projectID]; ok {
		batch := make([]PipelineEvent, len(buf.pipeBuf))
		copy(batch, buf.pipeBuf)
		go safeReplayPipeline(ch, batch)
	}
	return ch
}

func (eb *EventBus) SubscribeSteps(projectID string) <-chan StepEvent {
	eb.mu.Lock()
	defer eb.mu.Unlock()

	ch := make(chan StepEvent, 64)
	eb.stepChs[projectID] = ch

	if buf, ok := eb.buffers[projectID]; ok {
		batch := make([]StepEvent, len(buf.stepBuf))
		copy(batch, buf.stepBuf)
		go safeReplaySteps(ch, batch)
	}
	return ch
}

func safeReplayPipeline(ch chan<- PipelineEvent, events []PipelineEvent) {
	defer func() { recover() }()
	for _, ev := range events {
		select {
		case ch <- ev:
		default:
			return
		}
	}
}

func safeReplaySteps(ch chan<- StepEvent, events []StepEvent) {
	defer func() { recover() }()
	for _, ev := range events {
		select {
		case ch <- ev:
		default:
			return
		}
	}
}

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

func (eb *EventBus) ResetBuffer(projectID string) {
	eb.mu.Lock()
	defer eb.mu.Unlock()
	delete(eb.buffers, projectID)
}

func (eb *EventBus) Emit(event PipelineEvent) {
	eb.mu.Lock()
	defer eb.mu.Unlock()

	if _, ok := eb.buffers[event.ProjectID]; !ok {
		eb.buffers[event.ProjectID] = &projectBuffers{}
	}
	buf := eb.buffers[event.ProjectID]
	if len(buf.pipeBuf) >= maxBufferedEvents {
		buf.pipeBuf = buf.pipeBuf[1:]
	}
	buf.pipeBuf = append(buf.pipeBuf, event)

	if ch, ok := eb.subscribers[event.ProjectID]; ok {
		select {
		case ch <- event:
		default:
		}
	}
}

func (eb *EventBus) EmitStep(projectID string, ev StepEvent) {
	eb.mu.Lock()
	defer eb.mu.Unlock()

	if _, ok := eb.buffers[projectID]; !ok {
		eb.buffers[projectID] = &projectBuffers{}
	}
	buf := eb.buffers[projectID]
	if len(buf.stepBuf) >= maxBufferedEvents {
		buf.stepBuf = buf.stepBuf[1:]
	}
	buf.stepBuf = append(buf.stepBuf, ev)

	if ch, ok := eb.stepChs[projectID]; ok {
		select {
		case ch <- ev:
		default:
		}
	}
}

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
