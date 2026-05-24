package auth

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Handler struct {
	store *UserStore
}

func NewHandler(store *UserStore) *Handler {
	return &Handler{store: store}
}

type RegisterRequest struct {
	Email       string `json:"email"`
	Password    string `json:"password"`
	DisplayName string `json:"display_name"`
	InviteCode  string `json:"invite_code"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type TokenResponse struct {
	UserID       string `json:"user_id"`
	Email        string `json:"email"`
	DisplayName  string `json:"display_name"`
	Role         string `json:"role"`
	Credits      int    `json:"credits"`
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/auth/register", h.Register)
	mux.HandleFunc("POST /api/auth/login", h.Login)
	mux.HandleFunc("POST /api/auth/refresh", h.Refresh)
	mux.HandleFunc("POST /api/auth/logout", h.Logout)
	mux.HandleFunc("GET /api/auth/me", h.Me)
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, code, msg string) {
	writeJSON(w, status, map[string]string{"code": code, "message": msg})
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, 400, "BAD_REQUEST", "invalid body")
		return
	}
	if req.Email == "" || !emailRegex.MatchString(req.Email) {
		writeError(w, 400, "INVALID_EMAIL", "邮箱格式不正确")
		return
	}
	if len(req.Password) < 6 {
		writeError(w, 400, "WEAK_PASSWORD", "密码至少 6 位")
		return
	}
	if req.DisplayName == "" {
		req.DisplayName = req.Email[:strings.Index(req.Email, "@")]
	}
	if req.InviteCode == "" {
		writeError(w, 400, "INVITE_REQUIRED", "邀请码不能为空")
		return
	}

	existing, err := h.store.GetByEmail(req.Email)
	if err != nil {
		writeError(w, 500, "DB_ERROR", "服务器错误")
		return
	}
	if existing != nil {
		writeError(w, 409, "EMAIL_EXISTS", "邮箱已被注册")
		return
	}

	userID := uuid.New().String()
	if err := h.store.ValidateAndUseInviteCode(req.InviteCode, userID); err != nil {
		writeError(w, 400, "INVALID_INVITE", err.Error())
		return
	}

	hash, err := HashPassword(req.Password)
	if err != nil {
		writeError(w, 500, "HASH_ERROR", "服务器错误")
		return
	}

	if err := h.store.CreateUser(userID, req.Email, hash, req.DisplayName); err != nil {
		writeError(w, 500, "CREATE_ERROR", "创建用户失败")
		return
	}

	resp, err := h.makeTokenResponse(userID, req.Email, req.DisplayName, "user", 100)
	if err != nil {
		writeError(w, 500, "TOKEN_ERROR", "生成 Token 失败")
		return
	}
	writeJSON(w, 201, resp)
}
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, 400, "BAD_REQUEST", "invalid body")
		return
	}

	user, err := h.store.GetByEmail(req.Email)
	if err != nil {
		writeError(w, 500, "DB_ERROR", "服务器错误")
		return
	}
	if user == nil || user.Status != 1 {
		writeError(w, 401, "INVALID_CREDENTIALS", "邮箱或密码错误")
		return
	}
	if !CheckPassword(user.PasswordHash, req.Password) {
		writeError(w, 401, "INVALID_CREDENTIALS", "邮箱或密码错误")
		return
	}

	resp, err := h.makeTokenResponse(user.UserID, user.Email, user.DisplayName, user.Role, user.Credits)
	if err != nil {
		writeError(w, 500, "TOKEN_ERROR", "生成 Token 失败")
		return
	}
	writeJSON(w, 200, resp)
}

func (h *Handler) Refresh(w http.ResponseWriter, r *http.Request) {
	var req RefreshRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, 400, "BAD_REQUEST", "invalid body")
		return
	}

	userID, err := h.store.ValidateRefreshToken(req.RefreshToken)
	if err != nil {
		writeError(w, 401, "TOKEN_EXPIRED", "Refresh Token 无效或已过期")
		return
	}

	user, err := h.store.GetByID(userID)
	if err != nil || user == nil {
		writeError(w, 401, "USER_NOT_FOUND", "用户不存在")
		return
	}

	resp, err := h.makeTokenResponse(user.UserID, user.Email, user.DisplayName, user.Role, user.Credits)
	if err != nil {
		writeError(w, 500, "TOKEN_ERROR", "生成 Token 失败")
		return
	}
	writeJSON(w, 200, resp)
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	var req RefreshRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, 400, "BAD_REQUEST", "invalid body")
		return
	}

	userID, err := h.store.ValidateRefreshToken(req.RefreshToken)
	if err != nil {
		writeError(w, 200, "OK", "already logged out")
		return
	}

	_ = h.store.RevokeRefreshTokens(userID)
	writeJSON(w, 200, map[string]string{"status": "ok"})
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	authHeader := r.Header.Get("Authorization")
	if len(authHeader) < 8 || authHeader[:7] != "Bearer " {
		writeError(w, 401, "UNAUTHORIZED", "未登录")
		return
	}
	claims, err := ValidateToken(authHeader[7:])
	if err != nil {
		writeError(w, 401, "UNAUTHORIZED", "Token 无效")
		return
	}
	writeJSON(w, 200, map[string]interface{}{
		"user_id": claims.UserID,
		"email":   claims.Email,
		"role":    claims.Role,
	})
}

func (h *Handler) makeTokenResponse(userID, email, displayName, role string, credits int) (*TokenResponse, error) {
	accessToken, err := GenerateToken(userID, email, role)
	if err != nil {
		return nil, err
	}
	refreshRaw, refreshHash, err := GenerateRefreshToken()
	if err != nil {
		return nil, err
	}
	if err := h.store.SaveRefreshToken(refreshHash, userID, time.Now().Add(30*24*time.Hour).Unix()); err != nil {
		return nil, err
	}
	return &TokenResponse{
		UserID:       userID,
		Email:        email,
		DisplayName:  displayName,
		Role:         role,
		Credits:      credits,
		AccessToken:  accessToken,
		RefreshToken: refreshRaw,
		ExpiresIn:    int64(TokenExpiry.Seconds()),
	}, nil
}
