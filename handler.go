package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"btoms/engine"
	types "btoms/kitex_gen/ttoms/types"
)

// TtomsServiceImpl implements the last service interface defined in the IDL.
type TtomsServiceImpl struct {
	engine *engine.Engine
}

// NewTtomsServiceImpl creates a new handler with the given engine
func NewTtomsServiceImpl(eng *engine.Engine) *TtomsServiceImpl {
	return &TtomsServiceImpl{engine: eng}
}

// CreateProject 创建项目并启动编排流水线
func (s *TtomsServiceImpl) CreateProject(ctx context.Context, req *types.CreateProjectRequest) (resp *types.CreateProjectResponse, err error) {
	prompt := req.GetPrompt()
	if strings.TrimSpace(prompt) == "" {
		return &types.CreateProjectResponse{
			ProjectId: "",
			Title:     "",
			Status:    types.ProjectStatus_FAILED,
			StreamUrl: "",
		}, nil
	}

	return s.engine.CreateAndRun(ctx, prompt, req.GetSlots())
}

// GetProject implements the TtomsServiceImpl interface.
func (s *TtomsServiceImpl) GetProject(ctx context.Context, projectId string) (resp *types.ProjectDetail, err error) {
	return
}

// ListProjects implements the TtomsServiceImpl interface.
func (s *TtomsServiceImpl) ListProjects(ctx context.Context, req *types.ProjectListRequest) (resp *types.ProjectListResponse, err error) {
	return
}

// UpdateProject implements the TtomsServiceImpl interface.
func (s *TtomsServiceImpl) UpdateProject(ctx context.Context, req *types.UpdateProjectRequest) (err error) {
	return
}

// DeleteProject implements the TtomsServiceImpl interface.
func (s *TtomsServiceImpl) DeleteProject(ctx context.Context, projectId string) (err error) {
	return
}

// GetMissingSlots implements the TtomsServiceImpl interface.
func (s *TtomsServiceImpl) GetMissingSlots(ctx context.Context, projectId string) (resp *types.SlotMissingResponse, err error) {
	return
}

// SubmitSlots implements the TtomsServiceImpl interface.
func (s *TtomsServiceImpl) SubmitSlots(ctx context.Context, req *types.SlotSubmitRequest) (resp *types.SlotMissingResponse, err error) {
	return
}

// ListVersions implements the TtomsServiceImpl interface.
func (s *TtomsServiceImpl) ListVersions(ctx context.Context, projectId string) (resp *types.VersionListResponse, err error) {
	return
}

// RollbackVersion implements the TtomsServiceImpl interface.
func (s *TtomsServiceImpl) RollbackVersion(ctx context.Context, req *types.RollbackRequest) (resp *types.RollbackResponse, err error) {
	return
}

// GetVersionCode implements the TtomsServiceImpl interface.
func (s *TtomsServiceImpl) GetVersionCode(ctx context.Context, projectId string, versionId string) (resp *types.CodeContentResponse, err error) {
	return
}

// GetConversation implements the TtomsServiceImpl interface.
func (s *TtomsServiceImpl) GetConversation(ctx context.Context, projectId string, cursor string) (resp *types.ConversationListResponse, err error) {
	return
}

// GetUserProfile implements the TtomsServiceImpl interface.
func (s *TtomsServiceImpl) GetUserProfile(ctx context.Context) (resp *types.UserInfo, err error) {
	return
}

// GetBYOKConfig implements the TtomsServiceImpl interface.
func (s *TtomsServiceImpl) GetBYOKConfig(ctx context.Context) (resp *types.BYOKConfig, err error) {
	return
}

// UpdateBYOKConfig implements the TtomsServiceImpl interface.
func (s *TtomsServiceImpl) UpdateBYOKConfig(ctx context.Context, config *types.BYOKConfig) (err error) {
	return
}

// ValidateAPIKey implements the TtomsServiceImpl interface.
func (s *TtomsServiceImpl) ValidateAPIKey(ctx context.Context, req *types.ValidateAPIKeyRequest) (resp *types.ValidateAPIKeyResponse, err error) {
	return
}

// GetTokenUsage implements the TtomsServiceImpl interface.
func (s *TtomsServiceImpl) GetTokenUsage(ctx context.Context) (resp *types.TokenUsageReport, err error) {
	return
}

// handleSSE 处理 HTTP SSE 连接，转发 Engine 的流水线事件
func (s *TtomsServiceImpl) handleSSE(w http.ResponseWriter, r *http.Request) {
	projectID := extractProjectID(r.URL.Path)
	if projectID == "" {
		http.Error(w, "missing project_id", http.StatusBadRequest)
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming not supported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	pipeCh := s.engine.EventBus().Subscribe(projectID)
	stepCh := s.engine.EventBus().SubscribeSteps(projectID)

	ctx := r.Context()
	for {
		select {
		case <-ctx.Done():
			return
		case ev, ok := <-pipeCh:
			if !ok {
				return
			}
			sse := engine.ToSSEEvent(ev)
			writeSSE(w, flusher, ev.Stage, sse)
			if ev.Stage == "done" {
				return
			}
		case ev, ok := <-stepCh:
			if !ok {
				return
			}
			sse := engine.StepToSSEEvent(projectID, ev)
			writeSSE(w, flusher, "agent_progress", sse)
		}
	}
}

func writeSSE(w http.ResponseWriter, flusher http.Flusher, eventType engine.StageName, data interface{}) {
	b, err := json.Marshal(data)
	if err != nil {
		log.Printf("SSE marshal error: %v", err)
		return
	}
	if _, err := w.Write([]byte("event: " + string(eventType) + "\ndata: " + string(b) + "\n\n")); err != nil {
		return
	}
	flusher.Flush()
}

func extractProjectID(path string) string {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	for i, p := range parts {
		if p == "stream" && i > 0 {
			return parts[i-1]
		}
	}
	for _, p := range parts {
		if len(p) == 36 && strings.Count(p, "-") == 4 {
			return p
		}
	}
	return ""
}
