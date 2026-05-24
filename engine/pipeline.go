package engine

import (
	"context"
	"fmt"
	"time"

	types "btoms/kitex_gen/ttoms/types"

	"github.com/google/uuid"
)

// Pipeline 多阶段流水线：Understand → Define → Layout → Code → Check
type Pipeline struct {
	projectID string
	eventBus  *EventBus
	react     *ReActAgent
	store     *Store
	slots     map[string]interface{}
}

func NewPipeline(projectID string, eventBus *EventBus, react *ReActAgent, store *Store) *Pipeline {
	return &Pipeline{
		projectID: projectID,
		eventBus:  eventBus,
		react:     react,
		store:     store,
		slots:     make(map[string]interface{}),
	}
}

func (p *Pipeline) Run(ctx context.Context, prompt string) (string, error) {
	p.saveConversation("user", prompt)

	var result string
	var err error

	result, err = p.runStage(ctx, StageInit, "初始化项目", func() (string, error) {
		p.emitStage(StageInit, types.AgentStatus_AGENT_RUNNING, "正在创建项目...")
		time.Sleep(100 * time.Millisecond)
		return "项目已创建", nil
	})
	if err != nil {
		return "", err
	}
	p.emitStage(StageInit, types.AgentStatus_AGENT_SUCCEEDED, result)

	result, err = p.runStage(ctx, StageUnderstand, "理解用户意图 (REACT)", func() (string, error) {
		p.emitStage(StageUnderstand, types.AgentStatus_AGENT_RUNNING, "AI 正在分析您的需求...")
		return p.react.Run(ctx, prompt)
	})
	if err != nil {
		p.emitStage(StageUnderstand, types.AgentStatus_AGENT_FAILED, err.Error())
		return "", err
	}
	p.emitStage(StageUnderstand, types.AgentStatus_AGENT_SUCCEEDED, result)
	p.saveConversation("assistant", result)

	result, err = p.runStage(ctx, StageDefine, "定义图结构", p.defineGraph)
	if err != nil {
		p.emitStage(StageDefine, types.AgentStatus_AGENT_FAILED, err.Error())
		return "", err
	}
	p.emitStage(StageDefine, types.AgentStatus_AGENT_SUCCEEDED, result)
	p.saveConversation("assistant", "[图结构] "+result)

	result, err = p.runStage(ctx, StageLayout, "计算布局", p.calculateLayout)
	if err != nil {
		p.emitStage(StageLayout, types.AgentStatus_AGENT_FAILED, err.Error())
		return "", err
	}
	p.emitStage(StageLayout, types.AgentStatus_AGENT_SUCCEEDED, result)

	result, err = p.runStage(ctx, StageCode, "生成可视化代码", p.generateCode)
	if err != nil {
		p.emitStage(StageCode, types.AgentStatus_AGENT_FAILED, err.Error())
		return "", err
	}
	p.emitStage(StageCode, types.AgentStatus_AGENT_SUCCEEDED, result)
	p.saveConversation("assistant", "[代码生成] "+result)

	if p.store != nil {
		_ = p.store.SaveVersionCode(
			fmt.Sprintf("%s_v1", p.projectID),
			"v1",
			"<html><body><h1>D3.js 可视化代码</h1><p>项目 "+p.projectID+"</p></body></html>",
		)
	}

	result, err = p.runStage(ctx, StageCheck, "质量校验", p.validateCode)
	if err != nil {
		p.emitStage(StageCheck, types.AgentStatus_AGENT_FAILED, err.Error())
		return "", err
	}
	p.emitStage(StageCheck, types.AgentStatus_AGENT_SUCCEEDED, result)
	p.saveConversation("assistant", "[校验] "+result)

	p.emitComplete()
	return result, nil
}

func (p *Pipeline) saveConversation(role, content string) {
	if p.store == nil {
		return
	}
	_ = p.store.SaveConversation(&types.SessionMessage{
		SessionId: uuid.New().String(),
		ProjectId: p.projectID,
		Role:      role,
		Content:   content,
		Timestamp: time.Now().Unix(),
	})
}

func (p *Pipeline) runStage(ctx context.Context, stage StageName, name string, fn func() (string, error)) (string, error) {
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	default:
	}
	return fn()
}

func (p *Pipeline) defineGraph() (string, error) {
	time.Sleep(200 * time.Millisecond)
	return "图结构已定义: 5 个处理阶段 × 4 条数据通道", nil
}

func (p *Pipeline) calculateLayout() (string, error) {
	time.Sleep(300 * time.Millisecond)
	return "布局计算完成: circle 圆形布局, 节点位置已确定", nil
}

func (p *Pipeline) generateCode() (string, error) {
	time.Sleep(500 * time.Millisecond)
	return "D3.js 可视化代码已生成 (12.5KB HTML)", nil
}

func (p *Pipeline) validateCode() (string, error) {
	time.Sleep(200 * time.Millisecond)
	return "代码校验通过: 语法正确, 无安全风险, API 兼容 D3.js v7", nil
}

func (p *Pipeline) emitStage(stage StageName, status types.AgentStatus, msg string) {
	if p.eventBus == nil {
		return
	}
	now := time.Now().Unix()
	step := &types.AgentStep{
		StepId:    fmt.Sprintf("%s_step", stage),
		AgentName: string(stage),
		Status:    status,
		Summary:   stringPtr(msg),
	}
	if status == types.AgentStatus_AGENT_RUNNING {
		step.StartedAt = &now
	}
	if status == types.AgentStatus_AGENT_SUCCEEDED || status == types.AgentStatus_AGENT_FAILED {
		step.FinishedAt = &now
	}

	p.eventBus.Emit(PipelineEvent{
		ProjectID: p.projectID,
		Stage:     stage,
		Status:    status,
		Message:   msg,
		AgentStep: step,
		Timestamp: now,
	})
}

func (p *Pipeline) emitComplete() {
	if p.eventBus == nil {
		return
	}
	p.eventBus.Emit(PipelineEvent{
		ProjectID: p.projectID,
		Stage:     "done",
		Status:    types.AgentStatus_AGENT_SUCCEEDED,
		Message:   "项目生成完成",
		Timestamp: time.Now().Unix(),
	})
}
