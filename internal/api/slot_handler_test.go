package api

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/exerayy/avito-room-booking/internal/models"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
)

type mockSlotService struct {
	getAvailableSlotsFunc func(roomID uuid.UUID, date time.Time) ([]*models.Slot, error)
}

func (m *mockSlotService) GetAvailableSlots(roomID uuid.UUID, date time.Time) ([]*models.Slot, error) {
	if m.getAvailableSlotsFunc != nil {
		return m.getAvailableSlotsFunc(roomID, date)
	}
	return []*models.Slot{}, nil
}

type mockRoomServiceForSlot struct {
	listRoomsFunc func() ([]*models.Room, error)
}

func (m *mockRoomServiceForSlot) CreateRoom(name string, description *string, capacity *int) (*models.Room, error) {
	return nil, nil
}

func (m *mockRoomServiceForSlot) ListRooms() ([]*models.Room, error) {
	if m.listRoomsFunc != nil {
		return m.listRoomsFunc()
	}
	return []*models.Room{}, nil
}

func (m *mockRoomServiceForSlot) CreateSchedule(roomID uuid.UUID, daysOfWeek []int, startTime, endTime string) (*models.Schedule, error) {
	return nil, nil
}

func TestSlotHandler_ListAvailable(t *testing.T) {
	roomID := uuid.New()

	tests := []struct {
		name           string
		roomID         string
		dateParam      string
		mockSlotFunc   func(rid uuid.UUID, date time.Time) ([]*models.Slot, error)
		mockRoomFunc   func() ([]*models.Room, error)
		expectedStatus int
	}{
		{
			name:      "successful list",
			roomID:    roomID.String(),
			dateParam: "2026-03-25",
			mockSlotFunc: func(rid uuid.UUID, date time.Time) ([]*models.Slot, error) {
				return []*models.Slot{
					{
						ID:     uuid.New(),
						RoomID: rid,
						Start:  time.Now(),
						End:    time.Now().Add(30 * time.Minute),
					},
				}, nil
			},
			mockRoomFunc: func() ([]*models.Room, error) {
				return []*models.Room{
					{ID: roomID, Name: "Test Room"},
				}, nil
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "invalid room ID",
			roomID:         "invalid-uuid",
			dateParam:      "2026-03-25",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "missing date parameter",
			roomID:         roomID.String(),
			dateParam:      "",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "invalid date format",
			roomID:         roomID.String(),
			dateParam:      "invalid-date",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:      "room not found",
			roomID:    roomID.String(),
			dateParam: "2026-03-25",
			mockRoomFunc: func() ([]*models.Room, error) {
				return []*models.Room{}, nil
			},
			expectedStatus: http.StatusNotFound,
		},
		{
			name:      "room service error",
			roomID:    roomID.String(),
			dateParam: "2026-03-25",
			mockRoomFunc: func() ([]*models.Room, error) {
				return nil, errors.New("database error")
			},
			expectedStatus: http.StatusInternalServerError,
		},
		{
			name:      "slot service error",
			roomID:    roomID.String(),
			dateParam: "2026-03-25",
			mockSlotFunc: func(rid uuid.UUID, date time.Time) ([]*models.Slot, error) {
				return nil, errors.New("database error")
			},
			mockRoomFunc: func() ([]*models.Room, error) {
				return []*models.Room{
					{ID: roomID, Name: "Test Room"},
				}, nil
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockSlotSvc := &mockSlotService{getAvailableSlotsFunc: tt.mockSlotFunc}
			mockRoomSvc := &mockRoomServiceForSlot{listRoomsFunc: tt.mockRoomFunc}
			handler := NewSlotHandler(getLogger(), mockSlotSvc, mockRoomSvc)

			url := "/rooms/" + tt.roomID + "/slots/list"
			if tt.dateParam != "" {
				url += "?date=" + tt.dateParam
			}

			req := httptest.NewRequest("GET", url, nil)
			req = mux.SetURLVars(req, map[string]string{"roomId": tt.roomID})

			w := httptest.NewRecorder()

			handler.ListAvailable(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
		})
	}
}
