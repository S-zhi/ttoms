package main

import (
	types "btoms/kitex_gen/ttoms/types"
	"context"
)

// TtomsServiceImpl implements the last service interface defined in the IDL.
type TtomsServiceImpl struct{}

// CreateProject implements the TtomsServiceImpl interface.
func (s *TtomsServiceImpl) CreateProject(ctx context.Context, req *types.CreateProjectRequest) (resp *types.CreateProjectResponse, err error) {
	// TODO: Your code here...
	return
}

// GetProject implements the TtomsServiceImpl interface.
func (s *TtomsServiceImpl) GetProject(ctx context.Context, projectId string) (resp *types.ProjectDetail, err error) {
	// TODO: Your code here...
	return
}

// ListProjects implements the TtomsServiceImpl interface.
func (s *TtomsServiceImpl) ListProjects(ctx context.Context, req *types.ProjectListRequest) (resp *types.ProjectListResponse, err error) {
	// TODO: Your code here...
	return
}

// UpdateProject implements the TtomsServiceImpl interface.
func (s *TtomsServiceImpl) UpdateProject(ctx context.Context, req *types.UpdateProjectRequest) (err error) {
	// TODO: Your code here...
	return
}

// DeleteProject implements the TtomsServiceImpl interface.
func (s *TtomsServiceImpl) DeleteProject(ctx context.Context, projectId string) (err error) {
	// TODO: Your code here...
	return
}

// GetMissingSlots implements the TtomsServiceImpl interface.
func (s *TtomsServiceImpl) GetMissingSlots(ctx context.Context, projectId string) (resp *types.SlotMissingResponse, err error) {
	// TODO: Your code here...
	return
}

// SubmitSlots implements the TtomsServiceImpl interface.
func (s *TtomsServiceImpl) SubmitSlots(ctx context.Context, req *types.SlotSubmitRequest) (resp *types.SlotMissingResponse, err error) {
	// TODO: Your code here...
	return
}

// ListVersions implements the TtomsServiceImpl interface.
func (s *TtomsServiceImpl) ListVersions(ctx context.Context, projectId string) (resp *types.VersionListResponse, err error) {
	// TODO: Your code here...
	return
}

// RollbackVersion implements the TtomsServiceImpl interface.
func (s *TtomsServiceImpl) RollbackVersion(ctx context.Context, req *types.RollbackRequest) (resp *types.RollbackResponse, err error) {
	// TODO: Your code here...
	return
}

// GetVersionCode implements the TtomsServiceImpl interface.
func (s *TtomsServiceImpl) GetVersionCode(ctx context.Context, projectId string, versionId string) (resp *types.CodeContentResponse, err error) {
	// TODO: Your code here...
	return
}

// GetConversation implements the TtomsServiceImpl interface.
func (s *TtomsServiceImpl) GetConversation(ctx context.Context, projectId string, cursor string) (resp *types.ConversationListResponse, err error) {
	// TODO: Your code here...
	return
}

// GetUserProfile implements the TtomsServiceImpl interface.
func (s *TtomsServiceImpl) GetUserProfile(ctx context.Context) (resp *types.UserInfo, err error) {
	// TODO: Your code here...
	return
}

// GetBYOKConfig implements the TtomsServiceImpl interface.
func (s *TtomsServiceImpl) GetBYOKConfig(ctx context.Context) (resp *types.BYOKConfig, err error) {
	// TODO: Your code here...
	return
}

// UpdateBYOKConfig implements the TtomsServiceImpl interface.
func (s *TtomsServiceImpl) UpdateBYOKConfig(ctx context.Context, config *types.BYOKConfig) (err error) {
	// TODO: Your code here...
	return
}

// ValidateAPIKey implements the TtomsServiceImpl interface.
func (s *TtomsServiceImpl) ValidateAPIKey(ctx context.Context, req *types.ValidateAPIKeyRequest) (resp *types.ValidateAPIKeyResponse, err error) {
	// TODO: Your code here...
	return
}

// GetTokenUsage implements the TtomsServiceImpl interface.
func (s *TtomsServiceImpl) GetTokenUsage(ctx context.Context) (resp *types.TokenUsageReport, err error) {
	// TODO: Your code here...
	return
}
