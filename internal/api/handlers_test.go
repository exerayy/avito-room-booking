package api

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/exerayy/avito-room-booking/internal/models"
	"github.com/exerayy/avito-room-booking/internal/service"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
)

type mockRoomService struct {
	createRoomFunc     func(name string, description *string, capacity *int) (*models.Room, error)
	listRoomsFunc      func() ([]*models.Room, error)
	createScheduleFunc func(roomID uuid.UUID, daysOfWeek []int, startTime, endTime string) (*models.Schedule, error)
}

func (m *mockRoomService) CreateRoom(name string, description *string, capacity *int) (*models.Room, error) {
	if m.createRoomFunc != nil {
		return m.createRoomFunc(name, description, capacity)
	}
	return nil, nil
}

func (m *mockRoomService) ListRooms() ([]*models.Room, error) {
	if m.listRoomsFunc != nil {
		return m.listRoomsFunc()
	}
	return []*models.Room{}, nil
}

func (m *mockRoomService) CreateSchedule(roomID uuid.UUID, daysOfWeek []int, startTime, endTime string) (*models.Schedule, error) {
	if m.createScheduleFunc != nil {
		return m.createScheduleFunc(roomID, daysOfWeek, startTime, endTime)
	}
	return nil, nil
}

func getLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestAuthHandler_DummyLogin(t *testing.T) {
	handler := NewAuthHandler(getLogger(), "test-secret")

	tests := []struct {
		name           string
		payload        map[string]string
		expectedStatus int
	}{
		{
			name:           "valid admin role",
			payload:        map[string]string{"role": "admin"},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "valid user role",
			payload:        map[string]string{"role": "user"},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "invalid role",
			payload:        map[string]string{"role": "invalid"},
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, _ := json.Marshal(tt.payload)
			req := httptest.NewRequest("POST", "/dummyLogin", bytes.NewBuffer(body))
			w := httptest.NewRecorder()

			handler.DummyLogin(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedStatus == http.StatusOK {
				var resp TokenResponse
				json.NewDecoder(w.Body).Decode(&resp)
				assert.NotEmpty(t, resp.Token)
			}
		})
	}
}

func TestRoomHandler_Create(t *testing.T) {
	mockService := &mockRoomService{
		createRoomFunc: func(name string, description *string, capacity *int) (*models.Room, error) {
			return &models.Room{
				ID:          uuid.New(),
				Name:        name,
				Description: description,
				Capacity:    capacity,
			}, nil
		},
	}

	handler := NewRoomHandler(getLogger(), mockService)

	payload := map[string]interface{}{
		"name":        "Test Room",
		"description": "Test Description",
		"capacity":    10,
	}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest("POST", "/rooms/create", bytes.NewBuffer(body))
	w := httptest.NewRecorder()

	handler.Create(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var resp RoomResponse
	json.NewDecoder(w.Body).Decode(&resp)
	assert.Equal(t, "Test Room", resp.Room.Name)
}

func TestRoomHandler_Create_MissingName(t *testing.T) {
	mockService := &mockRoomService{}
	handler := NewRoomHandler(getLogger(), mockService)

	payload := map[string]interface{}{}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest("POST", "/rooms/create", bytes.NewBuffer(body))
	w := httptest.NewRecorder()

	handler.Create(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestRoomHandler_List(t *testing.T) {
	mockService := &mockRoomService{
		listRoomsFunc: func() ([]*models.Room, error) {
			return []*models.Room{
				{
					ID:   uuid.New(),
					Name: "Room 1",
				},
				{
					ID:   uuid.New(),
					Name: "Room 2",
				},
			}, nil
		},
	}

	handler := NewRoomHandler(getLogger(), mockService)

	req := httptest.NewRequest("GET", "/rooms/list", nil)
	w := httptest.NewRecorder()

	handler.List(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp RoomsListResponse
	json.NewDecoder(w.Body).Decode(&resp)
	assert.Len(t, resp.Rooms, 2)
}

func TestRoomHandler_List_Error(t *testing.T) {
	mockService := &mockRoomService{
		listRoomsFunc: func() ([]*models.Room, error) {
			return nil, assert.AnError
		},
	}

	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	handler := NewRoomHandler(log, mockService)

	req := httptest.NewRequest("GET", "/rooms/list", nil)
	w := httptest.NewRecorder()

	handler.List(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestRoomHandler_Create_Error(t *testing.T) {
	mockService := &mockRoomService{
		createRoomFunc: func(name string, description *string, capacity *int) (*models.Room, error) {
			return nil, assert.AnError
		},
	}

	handler := NewRoomHandler(getLogger(), mockService)

	payload := map[string]interface{}{
		"name": "Test Room",
	}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest("POST", "/rooms/create", bytes.NewBuffer(body))
	w := httptest.NewRecorder()

	handler.Create(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestRoomHandler_CreateSchedule(t *testing.T) {
	roomID := uuid.New()

	mockService := &mockRoomService{
		createScheduleFunc: func(rid uuid.UUID, daysOfWeek []int, startTime, endTime string) (*models.Schedule, error) {
			return &models.Schedule{
				ID:         uuid.New(),
				RoomID:     rid,
				DaysOfWeek: daysOfWeek,
				StartTime:  startTime,
				EndTime:    endTime,
			}, nil
		},
	}

	handler := NewRoomHandler(getLogger(), mockService)

	payload := map[string]interface{}{
		"roomId":     roomID.String(),
		"daysOfWeek": []int{1, 2, 3, 4, 5},
		"startTime":  "09:00",
		"endTime":    "18:00",
	}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest("POST", "/rooms/"+roomID.String()+"/schedule/create", bytes.NewBuffer(body))
	req = mux.SetURLVars(req, map[string]string{"roomId": roomID.String()})
	w := httptest.NewRecorder()

	handler.CreateSchedule(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
}

func TestRoomHandler_CreateSchedule_InvalidRoomID(t *testing.T) {
	mockService := &mockRoomService{}
	handler := NewRoomHandler(getLogger(), mockService)

	payload := map[string]interface{}{
		"roomId":     "invalid-uuid",
		"daysOfWeek": []int{1, 2, 3},
		"startTime":  "09:00",
		"endTime":    "18:00",
	}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest("POST", "/rooms/invalid-uuid/schedule/create", bytes.NewBuffer(body))
	req = mux.SetURLVars(req, map[string]string{"roomId": "invalid-uuid"})
	w := httptest.NewRecorder()

	handler.CreateSchedule(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestRoomHandler_CreateSchedule_MissingDaysOfWeek(t *testing.T) {
	roomID := uuid.New()
	mockService := &mockRoomService{}
	handler := NewRoomHandler(getLogger(), mockService)

	payload := map[string]interface{}{
		"roomId":    roomID.String(),
		"startTime": "09:00",
		"endTime":   "18:00",
	}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest("POST", "/rooms/"+roomID.String()+"/schedule/create", bytes.NewBuffer(body))
	req = mux.SetURLVars(req, map[string]string{"roomId": roomID.String()})
	w := httptest.NewRecorder()

	handler.CreateSchedule(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestRoomHandler_CreateSchedule_RoomNotFound(t *testing.T) {
	roomID := uuid.New()

	mockService := &mockRoomService{
		createScheduleFunc: func(rid uuid.UUID, daysOfWeek []int, startTime, endTime string) (*models.Schedule, error) {
			return nil, service.ErrRoomNotFound
		},
	}

	handler := NewRoomHandler(getLogger(), mockService)

	payload := map[string]interface{}{
		"roomId":     roomID.String(),
		"daysOfWeek": []int{1, 2, 3},
		"startTime":  "09:00",
		"endTime":    "18:00",
	}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest("POST", "/rooms/"+roomID.String()+"/schedule/create", bytes.NewBuffer(body))
	req = mux.SetURLVars(req, map[string]string{"roomId": roomID.String()})
	w := httptest.NewRecorder()

	handler.CreateSchedule(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestRoomHandler_CreateSchedule_AlreadyExists(t *testing.T) {
	roomID := uuid.New()

	mockService := &mockRoomService{
		createScheduleFunc: func(rid uuid.UUID, daysOfWeek []int, startTime, endTime string) (*models.Schedule, error) {
			return nil, service.ErrScheduleExists
		},
	}

	handler := NewRoomHandler(getLogger(), mockService)

	payload := map[string]interface{}{
		"roomId":     roomID.String(),
		"daysOfWeek": []int{1, 2, 3},
		"startTime":  "09:00",
		"endTime":    "18:00",
	}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest("POST", "/rooms/"+roomID.String()+"/schedule/create", bytes.NewBuffer(body))
	req = mux.SetURLVars(req, map[string]string{"roomId": roomID.String()})
	w := httptest.NewRecorder()

	handler.CreateSchedule(w, req)

	assert.Equal(t, http.StatusConflict, w.Code)
}

func TestRoomHandler_CreateSchedule_InvalidDaysOfWeek(t *testing.T) {
	roomID := uuid.New()

	mockService := &mockRoomService{
		createScheduleFunc: func(rid uuid.UUID, daysOfWeek []int, startTime, endTime string) (*models.Schedule, error) {
			return nil, service.ErrInvalidDaysOfWeek
		},
	}

	handler := NewRoomHandler(getLogger(), mockService)

	payload := map[string]interface{}{
		"roomId":     roomID.String(),
		"daysOfWeek": []int{1, 2, 8},
		"startTime":  "09:00",
		"endTime":    "18:00",
	}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest("POST", "/rooms/"+roomID.String()+"/schedule/create", bytes.NewBuffer(body))
	req = mux.SetURLVars(req, map[string]string{"roomId": roomID.String()})
	w := httptest.NewRecorder()

	handler.CreateSchedule(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}
