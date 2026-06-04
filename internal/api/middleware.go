package api

import (
	"context"
	"log/slog"
	"net/http"
	"strings"

	"github.com/exerayy/avito-room-booking/internal/auth"
	"github.com/google/uuid"
)

type contextKey string

const (
	userIDKey contextKey = "user_id"
	roleKey   contextKey = "role"
)

type Middleware struct {
	log       *slog.Logger
	jwtSecret string
}

func NewMiddleware(log *slog.Logger, jwtSecret string) *Middleware {
	return &Middleware{
		log:       log,
		jwtSecret: jwtSecret,
	}
}

func (m *Middleware) AuthRequired(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			respondError(m.log, w, http.StatusUnauthorized, ErrCodeUnauthorized, "отсутствует заголовок авторизации")
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			respondError(m.log, w, http.StatusUnauthorized, ErrCodeUnauthorized, "некорректный заголовок авторизации")
			return
		}

		claims, err := auth.ValidateToken(parts[1], m.jwtSecret)
		if err != nil {
			respondError(m.log, w, http.StatusUnauthorized, ErrCodeUnauthorized, "некорректный токен")
			return
		}

		ctx := context.WithValue(r.Context(), userIDKey, claims.UserID)
		ctx = context.WithValue(ctx, roleKey, claims.Role)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (m *Middleware) RequireRole(role string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userRole, ok := r.Context().Value(roleKey).(string)
			if !ok || userRole != role {
				respondError(m.log, w, http.StatusForbidden, ErrCodeForbidden, "недостаточно прав")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func GetUserIDFromContext(ctx context.Context) (uuid.UUID, bool) {
	userID, ok := ctx.Value(userIDKey).(uuid.UUID)
	return userID, ok
}

func GetRoleFromContext(ctx context.Context) (string, bool) {
	role, ok := ctx.Value(roleKey).(string)
	return role, ok
}
