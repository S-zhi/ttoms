package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

type MockChatModel struct {
	Tools []Tool
}

func NewMockChatModel(tools []Tool) *MockChatModel {
	return &MockChatModel{Tools: tools}
}

func (m *MockChatModel) Generate(ctx context.Context, messages []Message) (*ModelResponse, error) {
	lastMsg := messages[len(messages)-1]

	if lastMsg.Role == "tool" && m.allToolsUsed(messages) {
		return &ModelResponse{
			Content: "所有工具已执行完毕。用户的需求已分析，槽位已填充，代码已生成并通过校验。任务完成。",
		}, nil
	}

	if m.hasToolCall(messages, "analyze_prompt") {
		if m.hasToolCall(messages, "check_missing_slots") {
			if m.hasToolCall(messages, "fill_default_slots") {
				if m.hasToolCall(messages, "generate_title") {
					if m.hasToolCall(messages, "generate_visualization_code") {
						if m.hasToolCall(messages, "validate_code") {
							return &ModelResponse{
								Content: "所有阶段已完成。",
							}, nil
						}
						return m.makeToolCall("validate_code", "{}"), nil
					}
					return m.makeToolCall("generate_visualization_code", "{}"), nil
				}
				return m.makeToolCall("generate_title", lastMsg.Content), nil
			}
			return m.makeToolCall("fill_default_slots", "{}"), nil
		}
		return m.makeToolCall("check_missing_slots", "{}"), nil
	}

	if lastMsg.Role == "user" {
		return m.makeToolCall("analyze_prompt", lastMsg.Content), nil
	}

	return nil, fmt.Errorf("mock: 无法决定下一步")
}

func (m *MockChatModel) Stream(ctx context.Context, messages []Message) (<-chan *StreamChunk, error) {
	ch := make(chan *StreamChunk, 1)
	go func() {
		defer close(ch)
		resp, err := m.Generate(ctx, messages)
		if err != nil {
			return
		}
		if len(resp.ToolCalls) > 0 {
			b, _ := json.Marshal(resp.ToolCalls[0])
			ch <- &StreamChunk{Content: string(b), Done: true}
			return
		}
		ch <- &StreamChunk{Content: resp.Content, Done: true}
	}()
	return ch, nil
}

func (m *MockChatModel) makeToolCall(name, input string) *ModelResponse {
	return &ModelResponse{
		ToolCalls: []ToolCall{{ID: name + "_1", Name: name, Input: input}},
	}
}

func (m *MockChatModel) hasToolCall(messages []Message, name string) bool {
	for _, msg := range messages {
		if msg.Role == "assistant" {
			if strings.Contains(msg.Content, name) {
				return true
			}
			for _, tc := range msg.ToolCalls {
				if tc.Name == name {
					return true
				}
			}
		}
		if msg.Role == "tool" {
			return true
		}
	}
	return false
}

func (m *MockChatModel) allToolsUsed(messages []Message) bool {
	toolSet := make(map[string]struct{})
	for _, t := range m.Tools {
		toolSet[t.Name()] = struct{}{}
	}
	usedTools := 0
	for _, msg := range messages {
		if msg.Role == "assistant" {
			for name := range toolSet {
				if strings.Contains(msg.Content, name) {
					usedTools++
					delete(toolSet, name)
					break
				}
				for _, tc := range msg.ToolCalls {
					if tc.Name == name {
						usedTools++
						delete(toolSet, name)
						break
					}
				}
			}
		}
		if len(toolSet) == 0 {
			return true
		}
	}
	return usedTools >= len(m.Tools)
}
