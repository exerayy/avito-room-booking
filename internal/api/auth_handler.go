package api

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/exerayy/avito-room-booking/internal/auth"
	"github.com/google/uuid"
)

const (
	adminRole    = "admin"
	userRole     = "user"
	fixedAdminID = "00000000-0000-0000-0000-000000000001"
	fixedUserID  = "00000000-0000-0000-0000-000000000002"
)

type AuthHandler struct {
	log       *slog.Logger
	jwtSecret string
}

func NewAuthHandler(log *slog.Logger, jwtSecret string) *AuthHandler {
	return &AuthHandler{
		log:       log,
		jwtSecret: jwtSecret,
	}
}

type DummyLoginRequest struct {
	Role string `json:"role"`
}

type TokenResponse struct {
	Token string `json:"token"`
}

// DummyLogin godoc
// @Summary Получить тестовый JWT токен по роли
// @Description Выдает тестовый JWT для указанной роли (admin/user) с фиксированными UUID
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body DummyLoginRequest true "Роль пользователя"
// @Success 200 {object} TokenResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /dummyLogin [post]
func (h *AuthHandler) DummyLogin(w http.ResponseWriter, r *http.Request) {
	var req DummyLoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(h.log, w, http.StatusBadRequest, ErrCodeInvalidRequest, "некорректное тело запроса")
		return
	}

	if req.Role != adminRole && req.Role != userRole {
		respondError(h.log, w, http.StatusBadRequest, ErrCodeInvalidRequest, "некорректная роль")
		return
	}

	var userID uuid.UUID
	if req.Role == adminRole {
		userID = uuid.MustParse(fixedAdminID)
	} else {
		userID = uuid.MustParse(fixedUserID)
	}

	token, err := auth.GenerateToken(userID, req.Role, h.jwtSecret)
	if err != nil {
		respondError(h.log, w, http.StatusInternalServerError, ErrCodeInternalError, "не удалось сгенерировать токен")
		return
	}

	respondJSON(h.log, w, http.StatusOK, TokenResponse{Token: token})
}
