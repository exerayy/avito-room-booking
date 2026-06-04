package api

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/exerayy/avito-room-booking/internal/models"
	"github.com/exerayy/avito-room-booking/internal/service"
)

type AuthService interface {
	Register(email, password string, role models.Role) (*models.User, error)
	Login(email, password string) (string, error)
}

type AuthHandlerFull struct {
	log         *slog.Logger
	authService AuthService
	jwtSecret   string
}

func NewAuthHandlerFull(log *slog.Logger, authService AuthService, jwtSecret string) *AuthHandlerFull {
	return &AuthHandlerFull{
		log:         log,
		authService: authService,
		jwtSecret:   jwtSecret,
	}
}

type RegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

type UserResponse struct {
	User *models.User `json:"user"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Register godoc
// @Summary Регистрация нового пользователя
// @Description Создает нового пользователя с email и паролем
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body RegisterRequest true "Данные для регистрации"
// @Success 201 {object} UserResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /register [post]
func (h *AuthHandlerFull) Register(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(h.log, w, http.StatusBadRequest, ErrCodeInvalidRequest, "некорректное тело запроса")
		return
	}

	if req.Email == "" || req.Password == "" || req.Role == "" {
		respondError(h.log, w, http.StatusBadRequest, ErrCodeInvalidRequest, "email, пароль и роль обязательны")
		return
	}

	if req.Role != "admin" && req.Role != "user" {
		respondError(h.log, w, http.StatusBadRequest, ErrCodeInvalidRequest, "некорректная роль")
		return
	}

	user, err := h.authService.Register(req.Email, req.Password, models.Role(req.Role))
	if err != nil {
		if errors.Is(err, service.ErrEmailAlreadyExists) {
			respondError(h.log, w, http.StatusBadRequest, ErrCodeInvalidRequest, "email уже существует")
			return
		}
		respondError(h.log, w, http.StatusInternalServerError, ErrCodeInternalError, "не удалось зарегистрировать пользователя")
		return
	}

	respondJSON(h.log, w, http.StatusCreated, UserResponse{User: user})
}

// Login godoc
// @Summary Авторизация по email и паролю
// @Description Авторизует пользователя и возвращает JWT токен
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body LoginRequest true "Данные для входа"
// @Success 200 {object} TokenResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /login [post]
func (h *AuthHandlerFull) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(h.log, w, http.StatusBadRequest, ErrCodeInvalidRequest, "некорректное тело запроса")
		return
	}

	if req.Email == "" || req.Password == "" {
		respondError(h.log, w, http.StatusBadRequest, ErrCodeInvalidRequest, "email и пароль обязательны")
		return
	}

	token, err := h.authService.Login(req.Email, req.Password)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			respondError(h.log, w, http.StatusUnauthorized, ErrCodeUnauthorized, "неверные учетные данные")
			return
		}
		respondError(h.log, w, http.StatusInternalServerError, ErrCodeInternalError, "не удалось выполнить вход")
		return
	}

	respondJSON(h.log, w, http.StatusOK, TokenResponse{Token: token})
}

func (h *AuthHandlerFull) DummyLogin(w http.ResponseWriter, r *http.Request) {
	handler := NewAuthHandler(h.log, h.jwtSecret)
	handler.DummyLogin(w, r)
}
