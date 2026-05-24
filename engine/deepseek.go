package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	openai "github.com/sashabaranov/go-openai"
)

type DeepSeekChatModel struct {
	client *openai.Client
	model  string
	tools  []Tool
}

func NewDeepSeekChatModel(apiKey, baseURL, modelName string, tools []Tool) *DeepSeekChatModel {
	cfg := openai.DefaultConfig(apiKey)
	if baseURL != "" {
		cfg.BaseURL = baseURL
	} else {
		cfg.BaseURL = "https://api.deepseek.com"
	}
	if modelName == "" {
		modelName = "deepseek-chat"
	}
	return &DeepSeekChatModel{
		client: openai.NewClientWithConfig(cfg),
		model:  modelName,
		tools:  tools,
	}
}

func (m *DeepSeekChatModel) Generate(ctx context.Context, messages []Message) (*ModelResponse, error) {
	oaiMsgs := m.convertMessages(messages)
	oaiTools := m.convertTools()

	req := openai.ChatCompletionRequest{
		Model:    m.model,
		Messages: oaiMsgs,
		Tools:    oaiTools,
	}

	resp, err := m.client.CreateChatCompletion(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("deepseek api: %w", err)
	}
	if len(resp.Choices) == 0 {
		return nil, fmt.Errorf("deepseek: no choices in response")
	}
	choice := resp.Choices[0]

	if len(choice.Message.ToolCalls) > 0 {
		var toolCalls []ToolCall
		for _, tc := range choice.Message.ToolCalls {
			args := strings.TrimSpace(tc.Function.Arguments)
			if args == "" {
				args = "{}"
			}
			toolCalls = append(toolCalls, ToolCall{
				ID:    tc.ID,
				Name:  tc.Function.Name,
				Input: args,
			})
		}
		return &ModelResponse{ToolCalls: toolCalls}, nil
	}

	return &ModelResponse{Content: choice.Message.Content}, nil
}

func (m *DeepSeekChatModel) Stream(ctx context.Context, messages []Message) (<-chan *StreamChunk, error) {
	oaiMsgs := m.convertMessages(messages)

	req := openai.ChatCompletionRequest{
		Model:    m.model,
		Messages: oaiMsgs,
		Stream:   true,
	}

	stream, err := m.client.CreateChatCompletionStream(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("deepseek stream: %w", err)
	}

	ch := make(chan *StreamChunk, 32)
	go func() {
		defer close(ch)
		defer stream.Close()

		var sb strings.Builder
		for {
			resp, recvErr := stream.Recv()
			if recvErr != nil {
				if recvErr == io.EOF {
					if sb.Len() > 0 {
						ch <- &StreamChunk{Content: sb.String(), Done: true}
					}
					return
				}
				return
			}
			if len(resp.Choices) > 0 {
				delta := resp.Choices[0].Delta.Content
				if delta != "" {
					sb.WriteString(delta)
					ch <- &StreamChunk{Content: delta}
				}
			}
		}
	}()
	return ch, nil
}

func (m *DeepSeekChatModel) convertMessages(msgs []Message) []openai.ChatCompletionMessage {
	var result []openai.ChatCompletionMessage
	for _, msg := range msgs {
		switch msg.Role {
		case "system":
			result = append(result, openai.ChatCompletionMessage{Role: openai.ChatMessageRoleSystem, Content: msg.Content})
		case "user":
			result = append(result, openai.ChatCompletionMessage{Role: openai.ChatMessageRoleUser, Content: msg.Content})
		case "assistant":
			oaiMsg := openai.ChatCompletionMessage{Role: openai.ChatMessageRoleAssistant, Content: msg.Content}
			if len(msg.ToolCalls) > 0 {
				for _, tc := range msg.ToolCalls {
					oaiMsg.ToolCalls = append(oaiMsg.ToolCalls, openai.ToolCall{
						ID:   tc.ID,
						Type: openai.ToolTypeFunction,
						Function: openai.FunctionCall{
							Name:      tc.Name,
							Arguments: tc.Input,
						},
					})
				}
			}
			result = append(result, oaiMsg)
		case "tool":
			result = append(result, openai.ChatCompletionMessage{
				Role:       openai.ChatMessageRoleTool,
				Content:    msg.Content,
				ToolCallID: msg.ToolCallID,
			})
		}
	}
	return result
}

func (m *DeepSeekChatModel) convertTools() []openai.Tool {
	if len(m.tools) == 0 {
		return nil
	}
	var oaiTools []openai.Tool
	for _, t := range m.tools {
		params := map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"input": map[string]interface{}{
					"type":        "string",
					"description": "工具调用参数，JSON 格式字符串",
				},
			},
			"required": []string{"input"},
		}
		paramsJSON, _ := json.Marshal(params)
		oaiTools = append(oaiTools, openai.Tool{
			Type: openai.ToolTypeFunction,
			Function: &openai.FunctionDefinition{
				Name:        t.Name(),
				Description: t.Description(),
				Parameters:  paramsJSON,
			},
		})
	}
	return oaiTools
}
