package auth

import (
	"context"
	"net/http"
	"strings"
)

type contextKey string

const (
	CtxUserID  contextKey = "user_id"
	CtxEmail   contextKey = "email"
	CtxRole    contextKey = "role"
)

func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "OPTIONS" {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			w.WriteHeader(http.StatusNoContent)
			return
		}

		if isPublicPath(r.URL.Path, r.Method) {
			next.ServeHTTP(w, r)
			return
		}

		authHeader := r.Header.Get("Authorization")
		if len(authHeader) < 8 || !strings.EqualFold(authHeader[:7], "Bearer ") {
			writeError(w, 401, "UNAUTHORIZED", "请先登录")
			return
		}

		claims, err := ValidateToken(authHeader[7:])
		if err != nil {
			writeError(w, 401, "UNAUTHORIZED", "Token 无效或已过期")
			return
		}

		ctx := context.WithValue(r.Context(), CtxUserID, claims.UserID)
		ctx = context.WithValue(ctx, CtxEmail, claims.Email)
		ctx = context.WithValue(ctx, CtxRole, claims.Role)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func isPublicPath(path, method string) bool {
	paths := []string{
		"/health",
		"/api/auth/register",
		"/api/auth/login",
		"/api/auth/refresh",
	}
	for _, p := range paths {
		if path == p {
			return true
		}
	}
	if path == "/" || path == "/index.html" {
		return true
	}
	if len(path) > 20 && path[:14] == "/api/project/" && path[len(path)-7:] == "/stream" {
		return true
	}
	return false
}

func GetUserID(ctx context.Context) string {
	v, _ := ctx.Value(CtxUserID).(string)
	return v
}

func GetUserEmail(ctx context.Context) string {
	v, _ := ctx.Value(CtxEmail).(string)
	return v
}
