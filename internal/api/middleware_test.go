package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/exerayy/avito-room-booking/internal/auth"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestMiddleware_AuthRequired(t *testing.T) {
	secret := "test-secret"
	middleware := NewMiddleware(getLogger(), secret)

	userID := uuid.New()
	token, _ := auth.GenerateToken(userID, "user", secret)

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	tests := []struct {
		name           string
		authHeader     string
		expectedStatus int
	}{
		{
			name:           "valid token",
			authHeader:     "Bearer " + token,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "missing header",
			authHeader:     "",
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "invalid format",
			authHeader:     "InvalidFormat",
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "invalid token",
			authHeader:     "Bearer invalid.token.here",
			expectedStatus: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/test", nil)
			if tt.authHeader != "" {
				req.Header.Set("Authorization", tt.authHeader)
			}
			w := httptest.NewRecorder()

			middleware.AuthRequired(handler).ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
		})
	}
}

func TestMiddleware_RequireRole(t *testing.T) {
	secret := "test-secret"
	middleware := NewMiddleware(getLogger(), secret)

	adminID := uuid.New()
	adminToken, _ := auth.GenerateToken(adminID, "admin", secret)

	userID := uuid.New()
	userToken, _ := auth.GenerateToken(userID, "user", secret)

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	tests := []struct {
		name           string
		token          string
		requiredRole   string
		expectedStatus int
	}{
		{
			name:           "admin accessing admin endpoint",
			token:          adminToken,
			requiredRole:   "admin",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "user accessing user endpoint",
			token:          userToken,
			requiredRole:   "user",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "user accessing admin endpoint",
			token:          userToken,
			requiredRole:   "admin",
			expectedStatus: http.StatusForbidden,
		},
		{
			name:           "admin accessing user endpoint",
			token:          adminToken,
			requiredRole:   "user",
			expectedStatus: http.StatusForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/test", nil)
			req.Header.Set("Authorization", "Bearer "+tt.token)

			w := httptest.NewRecorder()

			authMiddleware := middleware.AuthRequired(middleware.RequireRole(tt.requiredRole)(handler))
			authMiddleware.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
		})
	}
}

func TestGetUserIDFromContext(t *testing.T) {
	userID := uuid.New()
	ctx := context.WithValue(context.Background(), userIDKey, userID)

	retrievedID, ok := GetUserIDFromContext(ctx)

	assert.True(t, ok)
	assert.Equal(t, userID, retrievedID)
}

func TestGetRoleFromContext(t *testing.T) {
	role := "admin"
	ctx := context.WithValue(context.Background(), roleKey, role)

	retrievedRole, ok := GetRoleFromContext(ctx)

	assert.True(t, ok)
	assert.Equal(t, role, retrievedRole)
}
