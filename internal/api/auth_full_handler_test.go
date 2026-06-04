package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/exerayy/avito-room-booking/internal/models"
	"github.com/exerayy/avito-room-booking/internal/service"
	"github.com/stretchr/testify/assert"
)

type mockAuthService struct {
	registerFunc func(email, password string, role models.Role) (*models.User, error)
	loginFunc    func(email, password string) (string, error)
}

func (m *mockAuthService) Register(email, password string, role models.Role) (*models.User, error) {
	if m.registerFunc != nil {
		return m.registerFunc(email, password, role)
	}
	return nil, nil
}

func (m *mockAuthService) Login(email, password string) (string, error) {
	if m.loginFunc != nil {
		return m.loginFunc(email, password)
	}
	return "", nil
}

func TestAuthHandlerFull_Register(t *testing.T) {
	tests := []struct {
		name           string
		payload        map[string]string
		mockFunc       func(email, password string, role models.Role) (*models.User, error)
		expectedStatus int
	}{
		{
			name: "successful registration",
			payload: map[string]string{
				"email":    "test@example.com",
				"password": "password123",
				"role":     "user",
			},
			mockFunc: func(email, password string, role models.Role) (*models.User, error) {
				return &models.User{Email: email, Role: role}, nil
			},
			expectedStatus: http.StatusCreated,
		},
		{
			name: "email already exists",
			payload: map[string]string{
				"email":    "existing@example.com",
				"password": "password123",
				"role":     "user",
			},
			mockFunc: func(email, password string, role models.Role) (*models.User, error) {
				return nil, service.ErrEmailAlreadyExists
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "missing email",
			payload: map[string]string{
				"password": "password123",
				"role":     "user",
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "invalid role",
			payload: map[string]string{
				"email":    "test@example.com",
				"password": "password123",
				"role":     "invalid",
			},
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := &mockAuthService{registerFunc: tt.mockFunc}
			handler := NewAuthHandlerFull(getLogger(), mockService, "test-secret")

			body, _ := json.Marshal(tt.payload)
			req := httptest.NewRequest("POST", "/register", bytes.NewBuffer(body))
			w := httptest.NewRecorder()

			handler.Register(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
		})
	}
}

func TestAuthHandlerFull_Login(t *testing.T) {
	tests := []struct {
		name           string
		payload        map[string]string
		mockFunc       func(email, password string) (string, error)
		expectedStatus int
	}{
		{
			name: "successful login",
			payload: map[string]string{
				"email":    "test@example.com",
				"password": "password123",
			},
			mockFunc: func(email, password string) (string, error) {
				return "valid-token", nil
			},
			expectedStatus: http.StatusOK,
		},
		{
			name: "invalid credentials",
			payload: map[string]string{
				"email":    "test@example.com",
				"password": "wrong",
			},
			mockFunc: func(email, password string) (string, error) {
				return "", service.ErrInvalidCredentials
			},
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name: "missing email",
			payload: map[string]string{
				"password": "password123",
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "internal error",
			payload: map[string]string{
				"email":    "test@example.com",
				"password": "password123",
			},
			mockFunc: func(email, password string) (string, error) {
				return "", errors.New("internal error")
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := &mockAuthService{loginFunc: tt.mockFunc}
			handler := NewAuthHandlerFull(getLogger(), mockService, "test-secret")

			body, _ := json.Marshal(tt.payload)
			req := httptest.NewRequest("POST", "/login", bytes.NewBuffer(body))
			w := httptest.NewRecorder()

			handler.Login(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
		})
	}
}

func TestAuthHandlerFull_Register_InvalidJSON(t *testing.T) {
	mockService := &mockAuthService{}
	handler := NewAuthHandlerFull(getLogger(), mockService, "test-secret")

	req := httptest.NewRequest("POST", "/register", bytes.NewBuffer([]byte("invalid json")))
	w := httptest.NewRecorder()

	handler.Register(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestAuthHandlerFull_Login_InvalidJSON(t *testing.T) {
	mockService := &mockAuthService{}
	handler := NewAuthHandlerFull(getLogger(), mockService, "test-secret")

	req := httptest.NewRequest("POST", "/login", bytes.NewBuffer([]byte("invalid json")))
	w := httptest.NewRecorder()

	handler.Login(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestAuthHandlerFull_Register_InternalError(t *testing.T) {
	mockService := &mockAuthService{
		registerFunc: func(email, password string, role models.Role) (*models.User, error) {
			return nil, errors.New("database error")
		},
	}
	handler := NewAuthHandlerFull(getLogger(), mockService, "test-secret")

	payload := map[string]string{
		"email":    "test@example.com",
		"password": "password123",
		"role":     "user",
	}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest("POST", "/register", bytes.NewBuffer(body))
	w := httptest.NewRecorder()

	handler.Register(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}
