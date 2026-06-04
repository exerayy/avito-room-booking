package api

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/exerayy/avito-room-booking/internal/models"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

const layout = "2006-01-02"

type SlotService interface {
	GetAvailableSlots(roomID uuid.UUID, date time.Time) ([]*models.Slot, error)
}

type SlotHandler struct {
	log         *slog.Logger
	slotService SlotService
	roomService RoomService
}

func NewSlotHandler(log *slog.Logger, slotService SlotService, roomService RoomService) *SlotHandler {
	return &SlotHandler{
		log:         log,
		slotService: slotService,
		roomService: roomService,
	}
}

type SlotsListResponse struct {
	Slots []*models.Slot `json:"slots"`
}

// ListAvailableSlots godoc
// @Summary Список доступных слотов
// @Description Возвращает список доступных для бронирования слотов по переговорке и дате
// @Tags Slots
// @Produce json
// @Param roomId path string true "ID переговорки"
// @Param date query string true "Дата в формате YYYY-MM-DD"
// @Success 200 {object} SlotsListResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Security BearerAuth
// @Router /rooms/{roomId}/slots/list [get]
func (h *SlotHandler) ListAvailable(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	roomIDStr := vars["roomId"]

	roomID, err := uuid.Parse(roomIDStr)
	if err != nil {
		respondError(h.log, w, http.StatusBadRequest, ErrCodeInvalidRequest, "некорректный ID переговорки")
		return
	}

	dateStr := r.URL.Query().Get("date")
	if dateStr == "" {
		respondError(h.log, w, http.StatusBadRequest, ErrCodeInvalidRequest, "параметр date обязателен")
		return
	}

	date, err := time.Parse(layout, dateStr)
	if err != nil {
		respondError(h.log, w, http.StatusBadRequest, ErrCodeInvalidRequest, "некорректный формат даты")
		return
	}

	rooms, err := h.roomService.ListRooms()
	if err != nil {
		respondError(h.log, w, http.StatusInternalServerError, ErrCodeInternalError, "не удалось проверить переговорку")
		return
	}

	roomExists := false
	for _, room := range rooms {
		if room.ID == roomID {
			roomExists = true
			break
		}
	}

	if !roomExists {
		respondError(h.log, w, http.StatusNotFound, ErrCodeRoomNotFound, "переговорка не найдена")
		return
	}

	slots, err := h.slotService.GetAvailableSlots(roomID, date)
	if err != nil {
		respondError(h.log, w, http.StatusInternalServerError, ErrCodeInternalError, "не удалось получить доступные слоты")
		return
	}

	respondJSON(h.log, w, http.StatusOK, SlotsListResponse{Slots: slots})
}
