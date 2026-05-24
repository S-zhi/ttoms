package main

import (
	"encoding/json"
	"net/http"

	types "btoms/kitex_gen/ttoms/types"
)

func (s *TtomsServiceImpl) registerREST(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/project/create", s.restCreateProject)
	mux.HandleFunc("GET /api/project/{id}", s.restGetProject)
	mux.HandleFunc("GET /api/projects", s.restListProjects)
	mux.HandleFunc("PATCH /api/project/{id}", s.restUpdateProject)
	mux.HandleFunc("DELETE /api/project/{id}", s.restDeleteProject)
	mux.HandleFunc("GET /api/project/{id}/slots/missing", s.restGetMissingSlots)
	mux.HandleFunc("POST /api/project/{id}/slots/submit", s.restSubmitSlots)
	mux.HandleFunc("GET /api/project/{id}/versions", s.restListVersions)
	mux.HandleFunc("POST /api/project/{id}/rollback", s.restRollbackVersion)
	mux.HandleFunc("GET /api/project/{id}/versions/{versionId}", s.restGetVersionCode)
	mux.HandleFunc("GET /api/project/{id}/conversation", s.restGetConversation)
	mux.HandleFunc("GET /api/user/profile", s.restGetUserProfile)
	mux.HandleFunc("GET /api/user/byok", s.restGetBYOKConfig)
	mux.HandleFunc("PUT /api/user/byok", s.restUpdateBYOKConfig)
	mux.HandleFunc("POST /api/llm/validate", s.restValidateAPIKey)
	mux.HandleFunc("POST /api/project/{id}/config", s.restSubmitConfig)
	mux.HandleFunc("POST /api/project/{id}/modify", s.restModifyProject)
	mux.HandleFunc("GET /api/user/token-usage", s.restGetTokenUsage)
}

func writeJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	if err := json.NewEncoder(w).Encode(data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func writeError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	http.Error(w, msg, code)
}

func corsPreflight(w http.ResponseWriter, r *http.Request) bool {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusNoContent)
		return true
	}
	return false
}

func (s *TtomsServiceImpl) restCreateProject(w http.ResponseWriter, r *http.Request) {
	if corsPreflight(w, r) {
		return
	}
	var req types.CreateProjectRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	resp, err := s.CreateProject(r.Context(), &req)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, resp)
}

func (s *TtomsServiceImpl) restGetProject(w http.ResponseWriter, r *http.Request) {
	if corsPreflight(w, r) {
		return
	}
	id := r.PathValue("id")
	resp, err := s.GetProject(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, resp)
}

func (s *TtomsServiceImpl) restListProjects(w http.ResponseWriter, r *http.Request) {
	if corsPreflight(w, r) {
		return
	}
	req := &types.ProjectListRequest{}
	if c := r.URL.Query().Get("cursor"); c != "" {
		req.Cursor = &c
	}
	resp, err := s.ListProjects(r.Context(), req)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, resp)
}

func (s *TtomsServiceImpl) restUpdateProject(w http.ResponseWriter, r *http.Request) {
	if corsPreflight(w, r) {
		return
	}
	id := r.PathValue("id")
	var req types.UpdateProjectRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	req.ProjectId = id
	if err := s.UpdateProject(r.Context(), &req); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, map[string]string{"status": "ok"})
}

func (s *TtomsServiceImpl) restDeleteProject(w http.ResponseWriter, r *http.Request) {
	if corsPreflight(w, r) {
		return
	}
	id := r.PathValue("id")
	if err := s.DeleteProject(r.Context(), id); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, map[string]string{"status": "ok"})
}

func (s *TtomsServiceImpl) restGetMissingSlots(w http.ResponseWriter, r *http.Request) {
	if corsPreflight(w, r) {
		return
	}
	id := r.PathValue("id")
	resp, err := s.GetMissingSlots(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, resp)
}

func (s *TtomsServiceImpl) restSubmitSlots(w http.ResponseWriter, r *http.Request) {
	if corsPreflight(w, r) {
		return
	}
	id := r.PathValue("id")
	var req types.SlotSubmitRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	req.ProjectId = id
	resp, err := s.SubmitSlots(r.Context(), &req)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, resp)
}

func (s *TtomsServiceImpl) restListVersions(w http.ResponseWriter, r *http.Request) {
	if corsPreflight(w, r) {
		return
	}
	id := r.PathValue("id")
	resp, err := s.ListVersions(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, resp)
}

func (s *TtomsServiceImpl) restRollbackVersion(w http.ResponseWriter, r *http.Request) {
	if corsPreflight(w, r) {
		return
	}
	id := r.PathValue("id")
	var req types.RollbackRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	req.ProjectId = id
	resp, err := s.RollbackVersion(r.Context(), &req)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, resp)
}

func (s *TtomsServiceImpl) restGetVersionCode(w http.ResponseWriter, r *http.Request) {
	if corsPreflight(w, r) {
		return
	}
	id := r.PathValue("id")
	vid := r.PathValue("versionId")
	resp, err := s.GetVersionCode(r.Context(), id, vid)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, resp)
}

func (s *TtomsServiceImpl) restGetConversation(w http.ResponseWriter, r *http.Request) {
	if corsPreflight(w, r) {
		return
	}
	id := r.PathValue("id")
	cursor := r.URL.Query().Get("cursor")
	resp, err := s.GetConversation(r.Context(), id, cursor)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, resp)
}

func (s *TtomsServiceImpl) restGetUserProfile(w http.ResponseWriter, r *http.Request) {
	if corsPreflight(w, r) {
		return
	}
	resp, err := s.GetUserProfile(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, resp)
}

func (s *TtomsServiceImpl) restGetBYOKConfig(w http.ResponseWriter, r *http.Request) {
	if corsPreflight(w, r) {
		return
	}
	resp, err := s.GetBYOKConfig(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, resp)
}

func (s *TtomsServiceImpl) restUpdateBYOKConfig(w http.ResponseWriter, r *http.Request) {
	if corsPreflight(w, r) {
		return
	}
	var config types.BYOKConfig
	if err := json.NewDecoder(r.Body).Decode(&config); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	if err := s.UpdateBYOKConfig(r.Context(), &config); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, map[string]string{"status": "ok"})
}

func (s *TtomsServiceImpl) restValidateAPIKey(w http.ResponseWriter, r *http.Request) {
	if corsPreflight(w, r) {
		return
	}
	var req types.ValidateAPIKeyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	resp, err := s.ValidateAPIKey(r.Context(), &req)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, resp)
}

func (s *TtomsServiceImpl) restGetTokenUsage(w http.ResponseWriter, r *http.Request) {
	if corsPreflight(w, r) {
		return
	}
	resp, err := s.GetTokenUsage(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, resp)
}

func (s *TtomsServiceImpl) restSubmitConfig(w http.ResponseWriter, r *http.Request) {
	if corsPreflight(w, r) {
		return
	}
	id := r.PathValue("id")
	var config map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&config); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	if err := s.engine.SubmitUserConfig(id, config); err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, map[string]string{"status": "ok"})
}

func (s *TtomsServiceImpl) restModifyProject(w http.ResponseWriter, r *http.Request) {
	if corsPreflight(w, r) {
		return
	}
	id := r.PathValue("id")
	var req struct {
		Instruction string `json:"instruction"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	if req.Instruction == "" {
		writeError(w, http.StatusBadRequest, "instruction is required")
		return
	}
	ownerID := "" // owner check inside engine
	if err := s.ModifyProject(r.Context(), id, req.Instruction, ownerID); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, map[string]string{"status": "ok"})
}
