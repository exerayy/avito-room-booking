package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/exerayy/avito-room-booking/internal/models"
	"github.com/exerayy/avito-room-booking/internal/service"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
)

type mockBookingService struct {
	createBookingFunc func(userID, slotID uuid.UUID, createConferenceLink bool) (*models.Booking, error)
	cancelBookingFunc func(bookingID, userID uuid.UUID) (*models.Booking, error)
	listAllFunc       func(page, pageSize int) ([]*models.Booking, *models.Pagination, error)
	listByUserFuture  func(userID uuid.UUID) ([]*models.Booking, error)
}

func (m *mockBookingService) CreateBooking(userID, slotID uuid.UUID, createConferenceLink bool) (*models.Booking, error) {
	if m.createBookingFunc != nil {
		return m.createBookingFunc(userID, slotID, createConferenceLink)
	}
	return nil, nil
}

func (m *mockBookingService) CancelBooking(bookingID, userID uuid.UUID) (*models.Booking, error) {
	if m.cancelBookingFunc != nil {
		return m.cancelBookingFunc(bookingID, userID)
	}
	return nil, nil
}

func (m *mockBookingService) ListAll(page, pageSize int) ([]*models.Booking, *models.Pagination, error) {
	if m.listAllFunc != nil {
		return m.listAllFunc(page, pageSize)
	}
	return []*models.Booking{}, nil, nil
}

func (m *mockBookingService) ListByUserFuture(userID uuid.UUID) ([]*models.Booking, error) {
	if m.listByUserFuture != nil {
		return m.listByUserFuture(userID)
	}
	return []*models.Booking{}, nil
}

func TestBookingHandler_Create(t *testing.T) {
	userID := uuid.New()
	slotID := uuid.New()

	tests := []struct {
		name           string
		payload        map[string]interface{}
		mockFunc       func(uid, sid uuid.UUID, createLink bool) (*models.Booking, error)
		expectedStatus int
		withContext    bool
	}{
		{
			name: "successful booking",
			payload: map[string]interface{}{
				"slotId": slotID.String(),
			},
			mockFunc: func(uid, sid uuid.UUID, createLink bool) (*models.Booking, error) {
				return &models.Booking{
					ID:     uuid.New(),
					SlotID: sid,
					UserID: uid,
					Status: models.BookingStatusActive,
				}, nil
			},
			expectedStatus: http.StatusCreated,
			withContext:    true,
		},
		{
			name:           "unauthorized",
			payload:        map[string]interface{}{"slotId": slotID.String()},
			expectedStatus: http.StatusUnauthorized,
			withContext:    false,
		},
		{
			name: "slot not found",
			payload: map[string]interface{}{
				"slotId": slotID.String(),
			},
			mockFunc: func(uid, sid uuid.UUID, createLink bool) (*models.Booking, error) {
				return nil, service.ErrSlotNotFound
			},
			expectedStatus: http.StatusNotFound,
			withContext:    true,
		},
		{
			name: "slot already booked",
			payload: map[string]interface{}{
				"slotId": slotID.String(),
			},
			mockFunc: func(uid, sid uuid.UUID, createLink bool) (*models.Booking, error) {
				return nil, service.ErrSlotAlreadyBooked
			},
			expectedStatus: http.StatusConflict,
			withContext:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := &mockBookingService{createBookingFunc: tt.mockFunc}
			handler := NewBookingHandler(getLogger(), mockService)

			body, _ := json.Marshal(tt.payload)
			req := httptest.NewRequest("POST", "/bookings/create", bytes.NewBuffer(body))

			if tt.withContext {
				ctx := context.WithValue(req.Context(), userIDKey, userID)
				req = req.WithContext(ctx)
			}

			w := httptest.NewRecorder()

			handler.Create(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
		})
	}
}

func TestBookingHandler_Cancel(t *testing.T) {
	userID := uuid.New()
	bookingID := uuid.New()

	tests := []struct {
		name           string
		bookingID      string
		mockFunc       func(bid, uid uuid.UUID) (*models.Booking, error)
		expectedStatus int
		withContext    bool
	}{
		{
			name:      "successful cancel",
			bookingID: bookingID.String(),
			mockFunc: func(bid, uid uuid.UUID) (*models.Booking, error) {
				return &models.Booking{
					ID:     bid,
					Status: models.BookingStatusCancelled,
				}, nil
			},
			expectedStatus: http.StatusOK,
			withContext:    true,
		},
		{
			name:           "unauthorized",
			bookingID:      bookingID.String(),
			expectedStatus: http.StatusUnauthorized,
			withContext:    false,
		},
		{
			name:      "booking not found",
			bookingID: bookingID.String(),
			mockFunc: func(bid, uid uuid.UUID) (*models.Booking, error) {
				return nil, service.ErrBookingNotFound
			},
			expectedStatus: http.StatusNotFound,
			withContext:    true,
		},
		{
			name:           "invalid booking ID",
			bookingID:      "invalid-uuid",
			expectedStatus: http.StatusBadRequest,
			withContext:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := &mockBookingService{cancelBookingFunc: tt.mockFunc}
			handler := NewBookingHandler(getLogger(), mockService)

			req := httptest.NewRequest("POST", "/bookings/"+tt.bookingID+"/cancel", nil)
			req = mux.SetURLVars(req, map[string]string{"bookingId": tt.bookingID})

			if tt.withContext {
				ctx := context.WithValue(req.Context(), userIDKey, userID)
				req = req.WithContext(ctx)
			}

			w := httptest.NewRecorder()

			handler.Cancel(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
		})
	}
}

func TestBookingHandler_ListAll(t *testing.T) {
	tests := []struct {
		name           string
		queryParams    string
		mockFunc       func(page, pageSize int) ([]*models.Booking, *models.Pagination, error)
		expectedStatus int
	}{
		{
			name:        "successful list",
			queryParams: "?page=1&pageSize=20",
			mockFunc: func(page, pageSize int) ([]*models.Booking, *models.Pagination, error) {
				return []*models.Booking{}, &models.Pagination{Page: 1, PageSize: 20, Total: 0}, nil
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "invalid page",
			queryParams:    "?page=invalid",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "invalid pageSize",
			queryParams:    "?pageSize=invalid",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:        "service error",
			queryParams: "",
			mockFunc: func(page, pageSize int) ([]*models.Booking, *models.Pagination, error) {
				return nil, nil, errors.New("database error")
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := &mockBookingService{listAllFunc: tt.mockFunc}
			handler := NewBookingHandler(getLogger(), mockService)

			req := httptest.NewRequest("GET", "/bookings/list"+tt.queryParams, nil)
			w := httptest.NewRecorder()

			handler.ListAll(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
		})
	}
}

func TestBookingHandler_ListMy(t *testing.T) {
	userID := uuid.New()

	tests := []struct {
		name           string
		mockFunc       func(uid uuid.UUID) ([]*models.Booking, error)
		expectedStatus int
		withContext    bool
	}{
		{
			name: "successful list",
			mockFunc: func(uid uuid.UUID) ([]*models.Booking, error) {
				return []*models.Booking{}, nil
			},
			expectedStatus: http.StatusOK,
			withContext:    true,
		},
		{
			name:           "unauthorized",
			expectedStatus: http.StatusUnauthorized,
			withContext:    false,
		},
		{
			name: "service error",
			mockFunc: func(uid uuid.UUID) ([]*models.Booking, error) {
				return nil, errors.New("database error")
			},
			expectedStatus: http.StatusInternalServerError,
			withContext:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := &mockBookingService{listByUserFuture: tt.mockFunc}
			handler := NewBookingHandler(getLogger(), mockService)

			req := httptest.NewRequest("GET", "/bookings/my", nil)

			if tt.withContext {
				ctx := context.WithValue(req.Context(), userIDKey, userID)
				req = req.WithContext(ctx)
			}

			w := httptest.NewRecorder()

			handler.ListMy(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
		})
	}
}

func TestBookingHandler_Create_SlotInPast(t *testing.T) {
	userID := uuid.New()
	slotID := uuid.New()

	mockService := &mockBookingService{
		createBookingFunc: func(uid, sid uuid.UUID, createLink bool) (*models.Booking, error) {
			return nil, service.ErrSlotInPast
		},
	}
	handler := NewBookingHandler(getLogger(), mockService)

	payload := map[string]interface{}{
		"slotId": slotID.String(),
	}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest("POST", "/bookings/create", bytes.NewBuffer(body))
	ctx := context.WithValue(req.Context(), userIDKey, userID)
	req = req.WithContext(ctx)

	w := httptest.NewRecorder()

	handler.Create(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestBookingHandler_Create_InternalError(t *testing.T) {
	userID := uuid.New()
	slotID := uuid.New()

	mockService := &mockBookingService{
		createBookingFunc: func(uid, sid uuid.UUID, createLink bool) (*models.Booking, error) {
			return nil, errors.New("internal error")
		},
	}
	handler := NewBookingHandler(getLogger(), mockService)

	payload := map[string]interface{}{
		"slotId": slotID.String(),
	}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest("POST", "/bookings/create", bytes.NewBuffer(body))
	ctx := context.WithValue(req.Context(), userIDKey, userID)
	req = req.WithContext(ctx)

	w := httptest.NewRecorder()

	handler.Create(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestBookingHandler_Cancel_InternalError(t *testing.T) {
	userID := uuid.New()
	bookingID := uuid.New()

	mockService := &mockBookingService{
		cancelBookingFunc: func(bid, uid uuid.UUID) (*models.Booking, error) {
			return nil, errors.New("internal error")
		},
	}
	handler := NewBookingHandler(getLogger(), mockService)

	req := httptest.NewRequest("POST", "/bookings/"+bookingID.String()+"/cancel", nil)
	req = mux.SetURLVars(req, map[string]string{"bookingId": bookingID.String()})
	ctx := context.WithValue(req.Context(), userIDKey, userID)
	req = req.WithContext(ctx)

	w := httptest.NewRecorder()

	handler.Cancel(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestBookingHandler_Create_InvalidJSON(t *testing.T) {
	userID := uuid.New()

	mockService := &mockBookingService{}
	handler := NewBookingHandler(getLogger(), mockService)

	req := httptest.NewRequest("POST", "/bookings/create", bytes.NewBuffer([]byte("invalid json")))
	ctx := context.WithValue(req.Context(), userIDKey, userID)
	req = req.WithContext(ctx)

	w := httptest.NewRecorder()

	handler.Create(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestBookingHandler_ListAll_InvalidPage(t *testing.T) {
	mockService := &mockBookingService{}
	handler := NewBookingHandler(getLogger(), mockService)

	req := httptest.NewRequest("GET", "/bookings/list?page=invalid", nil)
	w := httptest.NewRecorder()

	handler.ListAll(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestBookingHandler_ListAll_InvalidPageSize(t *testing.T) {
	mockService := &mockBookingService{}
	handler := NewBookingHandler(getLogger(), mockService)

	req := httptest.NewRequest("GET", "/bookings/list?pageSize=invalid", nil)
	w := httptest.NewRecorder()

	handler.ListAll(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestBookingHandler_ListAll_ServiceError(t *testing.T) {
	mockService := &mockBookingService{
		listAllFunc: func(page, pageSize int) ([]*models.Booking, *models.Pagination, error) {
			return nil, nil, errors.New("database error")
		},
	}
	handler := NewBookingHandler(getLogger(), mockService)

	req := httptest.NewRequest("GET", "/bookings/list", nil)
	w := httptest.NewRecorder()

	handler.ListAll(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}
