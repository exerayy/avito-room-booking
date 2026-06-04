package api

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/exerayy/avito-room-booking/internal/models"
	"github.com/exerayy/avito-room-booking/internal/service"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

type RoomService interface {
	CreateRoom(name string, description *string, capacity *int) (*models.Room, error)
	ListRooms() ([]*models.Room, error)
	CreateSchedule(roomID uuid.UUID, daysOfWeek []int, startTime, endTime string) (*models.Schedule, error)
}

type RoomHandler struct {
	log         *slog.Logger
	roomService RoomService
}

func NewRoomHandler(log *slog.Logger, roomService RoomService) *RoomHandler {
	return &RoomHandler{
		log:         log,
		roomService: roomService,
	}
}

type CreateRoomRequest struct {
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
	Capacity    *int    `json:"capacity,omitempty"`
}

type RoomResponse struct {
	Room *models.Room `json:"room"`
}

type RoomsListResponse struct {
	Rooms []*models.Room `json:"rooms"`
}

// CreateRoom godoc
// @Summary Создать переговорку
// @Description Создает новую переговорку (только для admin)
// @Tags Rooms
// @Accept json
// @Produce json
// @Param request body CreateRoomRequest true "Данные переговорки"
// @Success 201 {object} RoomResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Security BearerAuth
// @Router /rooms/create [post]
func (h *RoomHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateRoomRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(h.log, w, http.StatusBadRequest, ErrCodeInvalidRequest, "некорректное тело запроса")
		return
	}

	if req.Name == "" {
		respondError(h.log, w, http.StatusBadRequest, ErrCodeInvalidRequest, "название обязательно")
		return
	}

	room, err := h.roomService.CreateRoom(req.Name, req.Description, req.Capacity)
	if err != nil {
		respondError(h.log, w, http.StatusInternalServerError, ErrCodeInternalError, "не удалось создать переговорку")
		return
	}

	respondJSON(h.log, w, http.StatusCreated, RoomResponse{Room: room})
}

// ListRooms godoc
// @Summary Список переговорок
// @Description Возвращает список всех переговорок
// @Tags Rooms
// @Produce json
// @Success 200 {object} RoomsListResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Security BearerAuth
// @Router /rooms/list [get]
func (h *RoomHandler) List(w http.ResponseWriter, r *http.Request) {
	rooms, err := h.roomService.ListRooms()
	if err != nil {
		respondError(h.log, w, http.StatusInternalServerError, ErrCodeInternalError, "не удалось получить список переговорок")
		return
	}

	respondJSON(h.log, w, http.StatusOK, RoomsListResponse{Rooms: rooms})
}

type CreateScheduleRequest struct {
	RoomID     uuid.UUID `json:"roomId"`
	DaysOfWeek []int     `json:"daysOfWeek"`
	StartTime  string    `json:"startTime"`
	EndTime    string    `json:"endTime"`
}

type ScheduleResponse struct {
	Schedule *models.Schedule `json:"schedule"`
}

// CreateSchedule godoc
// @Summary Создать расписание переговорки
// @Description Создает расписание доступности переговорки (только для admin, только один раз)
// @Tags Schedules
// @Accept json
// @Produce json
// @Param roomId path string true "ID переговорки"
// @Param request body CreateScheduleRequest true "Данные расписания"
// @Success 201 {object} ScheduleResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Security BearerAuth
// @Router /rooms/{roomId}/schedule/create [post]
func (h *RoomHandler) CreateSchedule(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	roomIDStr := vars["roomId"]

	roomID, err := uuid.Parse(roomIDStr)
	if err != nil {
		respondError(h.log, w, http.StatusBadRequest, ErrCodeInvalidRequest, "некорректный ID переговорки")
		return
	}

	var req CreateScheduleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(h.log, w, http.StatusBadRequest, ErrCodeInvalidRequest, "некорректное тело запроса")
		return
	}

	if len(req.DaysOfWeek) == 0 {
		respondError(h.log, w, http.StatusBadRequest, ErrCodeInvalidRequest, "daysOfWeek обязательно")
		return
	}

	schedule, err := h.roomService.CreateSchedule(roomID, req.DaysOfWeek, req.StartTime, req.EndTime)
	if err != nil {
		if errors.Is(err, service.ErrRoomNotFound) {
			respondError(h.log, w, http.StatusNotFound, ErrCodeRoomNotFound, "переговорка не найдена")
			return
		}
		if errors.Is(err, service.ErrScheduleExists) {
			respondError(h.log, w, http.StatusConflict, ErrCodeScheduleExists, "расписание для этой переговорки уже существует и не может быть изменено")
			return
		}
		if errors.Is(err, service.ErrInvalidDaysOfWeek) {
			respondError(h.log, w, http.StatusBadRequest, ErrCodeInvalidRequest, "некорректные дни недели")
			return
		}
		respondError(h.log, w, http.StatusInternalServerError, ErrCodeInternalError, "не удалось создать расписание")
		return
	}

	respondJSON(h.log, w, http.StatusCreated, ScheduleResponse{Schedule: schedule})
}
