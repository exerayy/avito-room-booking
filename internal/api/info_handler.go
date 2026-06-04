package api

import (
	"log/slog"
	"net/http"
)

type InfoResponse struct {
	Status  string `json:"status"`
	Service string `json:"service"`
}

type InfoHandler struct {
	log         *slog.Logger
	roomService RoomService
}

func NewInfoHandler(log *slog.Logger) *InfoHandler {
	return &InfoHandler{
		log: log,
	}
}

// InfoHandler godoc
// @Summary Информация о сервисе
// @Description Возвращает информацию о текущем состоянии сервиса бронирования переговорных
// @Tags Info
// @Produce json
// @Success 200 {object} InfoResponse
// @Router /_info [get]
func (h *InfoHandler) InfoHandler(w http.ResponseWriter, r *http.Request) {
	respondJSON(h.log, w, http.StatusOK, InfoResponse{
		Status:  "ok",
		Service: "Room Booking",
	})
}
