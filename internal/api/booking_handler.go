package api

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/exerayy/avito-room-booking/internal/models"
	"github.com/exerayy/avito-room-booking/internal/service"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

const (
	defaultPage     = 1
	defaultPageSize = 20

	minPage     = 1
	minPageSize = 1
	maxPageSize = 100
)

type BookingService interface {
	CreateBooking(userID, slotID uuid.UUID, createConferenceLink bool) (*models.Booking, error)
	CancelBooking(bookingID, userID uuid.UUID) (*models.Booking, error)
	ListAll(page, pageSize int) ([]*models.Booking, *models.Pagination, error)
	ListByUserFuture(userID uuid.UUID) ([]*models.Booking, error)
}

type BookingHandler struct {
	log            *slog.Logger
	bookingService BookingService
}

func NewBookingHandler(log *slog.Logger, bookingService BookingService) *BookingHandler {
	return &BookingHandler{
		log:            log,
		bookingService: bookingService,
	}
}

type CreateBookingRequest struct {
	SlotID               uuid.UUID `json:"slotId"`
	CreateConferenceLink bool      `json:"createConferenceLink,omitempty"`
}

type BookingResponse struct {
	Booking *models.Booking `json:"booking"`
}

type BookingsListResponse struct {
	Bookings   []*models.Booking  `json:"bookings"`
	Pagination *models.Pagination `json:"pagination,omitempty"`
}

// CreateBooking godoc
// @Summary Создать бронь
// @Description Создает бронь на слот (только для user)
// @Tags Bookings
// @Accept json
// @Produce json
// @Param request body CreateBookingRequest true "Данные брони"
// @Success 201 {object} BookingResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Security BearerAuth
// @Router /bookings/create [post]
func (h *BookingHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := GetUserIDFromContext(r.Context())
	if !ok {
		respondError(h.log, w, http.StatusUnauthorized, ErrCodeUnauthorized, "не авторизован")
		return
	}

	var req CreateBookingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(h.log, w, http.StatusBadRequest, ErrCodeInvalidRequest, "некорректное тело запроса")
		return
	}

	booking, err := h.bookingService.CreateBooking(userID, req.SlotID, req.CreateConferenceLink)
	if err != nil {
		if errors.Is(err, service.ErrSlotNotFound) {
			respondError(h.log, w, http.StatusNotFound, ErrCodeSlotNotFound, "слот не найден")
			return
		}
		if errors.Is(err, service.ErrSlotAlreadyBooked) {
			respondError(h.log, w, http.StatusConflict, ErrCodeSlotAlreadyBooked, "слот уже забронирован")
			return
		}
		if errors.Is(err, service.ErrSlotInPast) {
			respondError(h.log, w, http.StatusBadRequest, ErrCodeInvalidRequest, "нельзя забронировать слот в прошлом")
			return
		}
		respondError(h.log, w, http.StatusInternalServerError, ErrCodeInternalError, "не удалось создать бронь")
		return
	}

	respondJSON(h.log, w, http.StatusCreated, BookingResponse{Booking: booking})
}

// CancelBooking godoc
// @Summary Отменить бронь
// @Description Отменяет бронь пользователя (только свою, только user)
// @Tags Bookings
// @Produce json
// @Param bookingId path string true "ID брони"
// @Success 200 {object} BookingResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Security BearerAuth
// @Router /bookings/{bookingId}/cancel [post]
func (h *BookingHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	userID, ok := GetUserIDFromContext(r.Context())
	if !ok {
		respondError(h.log, w, http.StatusUnauthorized, ErrCodeUnauthorized, "не авторизован")
		return
	}

	vars := mux.Vars(r)
	bookingIDStr := vars["bookingId"]

	bookingID, err := uuid.Parse(bookingIDStr)
	if err != nil {
		respondError(h.log, w, http.StatusBadRequest, ErrCodeInvalidRequest, "некорректный ID брони")
		return
	}

	booking, err := h.bookingService.CancelBooking(bookingID, userID)
	if err != nil {
		if errors.Is(err, service.ErrBookingNotFound) {
			respondError(h.log, w, http.StatusNotFound, ErrCodeBookingNotFound, "бронь не найдена")
			return
		}
		if errors.Is(err, service.ErrNotOwner) {
			respondError(h.log, w, http.StatusForbidden, ErrCodeForbidden, "нельзя отменить чужую бронь")
			return
		}
		respondError(h.log, w, http.StatusInternalServerError, ErrCodeInternalError, "не удалось отменить бронь")
		return
	}

	respondJSON(h.log, w, http.StatusOK, BookingResponse{Booking: booking})
}

// ListAllBookings godoc
// @Summary Список всех броней
// @Description Возвращает список всех броней с пагинацией (только для admin)
// @Tags Bookings
// @Produce json
// @Param page query int false "Номер страницы" default(1)
// @Param pageSize query int false "Размер страницы" default(20)
// @Success 200 {object} BookingsListResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Security BearerAuth
// @Router /bookings/list [get]
func (h *BookingHandler) ListAll(w http.ResponseWriter, r *http.Request) {
	pageStr := r.URL.Query().Get("page")
	pageSizeStr := r.URL.Query().Get("pageSize")

	page := defaultPage
	pageSize := defaultPageSize

	if pageStr != "" {
		p, err := strconv.Atoi(pageStr)
		if err != nil || p < minPage {
			respondError(h.log, w, http.StatusBadRequest, ErrCodeInvalidRequest, "некорректный параметр page")
			return
		}
		page = p
	}

	if pageSizeStr != "" {
		ps, err := strconv.Atoi(pageSizeStr)
		if err != nil || ps < minPageSize || ps > maxPageSize {
			respondError(h.log, w, http.StatusBadRequest, ErrCodeInvalidRequest, "некорректный параметр pageSize")
			return
		}
		pageSize = ps
	}

	bookings, pagination, err := h.bookingService.ListAll(page, pageSize)
	if err != nil {
		respondError(h.log, w, http.StatusInternalServerError, ErrCodeInternalError, "не удалось получить список броней")
		return
	}

	respondJSON(h.log, w, http.StatusOK, BookingsListResponse{
		Bookings:   bookings,
		Pagination: pagination,
	})
}

// ListMyBookings godoc
// @Summary Список своих броней
// @Description Возвращает список броней текущего пользователя (только для user)
// @Tags Bookings
// @Produce json
// @Success 200 {object} BookingsListResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Security BearerAuth
// @Router /bookings/my [get]
func (h *BookingHandler) ListMy(w http.ResponseWriter, r *http.Request) {
	userID, ok := GetUserIDFromContext(r.Context())
	if !ok {
		respondError(h.log, w, http.StatusUnauthorized, ErrCodeUnauthorized, "не авторизован")
		return
	}

	bookings, err := h.bookingService.ListByUserFuture(userID)
	if err != nil {
		respondError(h.log, w, http.StatusInternalServerError, ErrCodeInternalError, "не удалось получить список броней")
		return
	}

	respondJSON(h.log, w, http.StatusOK, BookingsListResponse{Bookings: bookings})
}
