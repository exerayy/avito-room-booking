package tests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const baseURL = "http://localhost:8080"

type TokenResponse struct {
	Token string `json:"token"`
}

type RoomResponse struct {
	Room struct {
		ID          uuid.UUID  `json:"id"`
		Name        string     `json:"name"`
		Description *string    `json:"description,omitempty"`
		Capacity    *int       `json:"capacity,omitempty"`
		CreatedAt   *time.Time `json:"createdAt,omitempty"`
	} `json:"room"`
}

type ScheduleResponse struct {
	Schedule struct {
		ID         uuid.UUID `json:"id"`
		RoomID     uuid.UUID `json:"roomId"`
		DaysOfWeek []int     `json:"daysOfWeek"`
		StartTime  string    `json:"startTime"`
		EndTime    string    `json:"endTime"`
	} `json:"schedule"`
}

type SlotsResponse struct {
	Slots []struct {
		ID     uuid.UUID `json:"id"`
		RoomID uuid.UUID `json:"roomId"`
		Start  time.Time `json:"start"`
		End    time.Time `json:"end"`
	} `json:"slots"`
}

type BookingResponse struct {
	Booking struct {
		ID             uuid.UUID  `json:"id"`
		SlotID         uuid.UUID  `json:"slotId"`
		UserID         uuid.UUID  `json:"userId"`
		Status         string     `json:"status"`
		ConferenceLink *string    `json:"conferenceLink,omitempty"`
		CreatedAt      *time.Time `json:"createdAt,omitempty"`
	} `json:"booking"`
}

func getToken(t *testing.T, role string) string {
	payload := map[string]string{"role": role}
	body, _ := json.Marshal(payload)

	resp, err := http.Post(baseURL+"/dummyLogin", "application/json", bytes.NewBuffer(body))
	require.NoError(t, err)
	defer resp.Body.Close()

	require.Equal(t, http.StatusOK, resp.StatusCode)

	var tokenResp TokenResponse
	err = json.NewDecoder(resp.Body).Decode(&tokenResp)
	require.NoError(t, err)

	return tokenResp.Token
}

func TestE2E_CreateRoomScheduleAndBooking(t *testing.T) {
	adminToken := getToken(t, "admin")
	userToken := getToken(t, "user")

	roomPayload := map[string]interface{}{
		"name":        "Test Conference Room",
		"description": "E2E Test Room",
		"capacity":    10,
	}
	body, _ := json.Marshal(roomPayload)

	req, _ := http.NewRequest("POST", baseURL+"/rooms/create", bytes.NewBuffer(body))
	req.Header.Set("Authorization", "Bearer "+adminToken)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	require.Equal(t, http.StatusCreated, resp.StatusCode)

	var roomResp RoomResponse
	err = json.NewDecoder(resp.Body).Decode(&roomResp)
	require.NoError(t, err)
	roomID := roomResp.Room.ID

	schedulePayload := map[string]interface{}{
		"roomId":     roomID,
		"daysOfWeek": []int{1, 2, 3, 4, 5},
		"startTime":  "09:00",
		"endTime":    "18:00",
	}
	body, _ = json.Marshal(schedulePayload)

	req, _ = http.NewRequest("POST", fmt.Sprintf("%s/rooms/%s/schedule/create", baseURL, roomID), bytes.NewBuffer(body))
	req.Header.Set("Authorization", "Bearer "+adminToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err = client.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	require.Equal(t, http.StatusCreated, resp.StatusCode)

	nextWeekday := time.Now().UTC().Add(24 * time.Hour)
	for nextWeekday.Weekday() == time.Saturday || nextWeekday.Weekday() == time.Sunday {
		nextWeekday = nextWeekday.Add(24 * time.Hour)
	}
	dateStr := nextWeekday.Format("2006-01-02")

	req, _ = http.NewRequest("GET", fmt.Sprintf("%s/rooms/%s/slots/list?date=%s", baseURL, roomID, dateStr), nil)
	req.Header.Set("Authorization", "Bearer "+userToken)

	resp, err = client.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	require.Equal(t, http.StatusOK, resp.StatusCode)

	var slotsResp SlotsResponse
	err = json.NewDecoder(resp.Body).Decode(&slotsResp)
	require.NoError(t, err)

	require.NotEmpty(t, slotsResp.Slots, "Expected at least one available slot")
	slotID := slotsResp.Slots[0].ID

	bookingPayload := map[string]interface{}{
		"slotId": slotID,
	}
	body, _ = json.Marshal(bookingPayload)

	req, _ = http.NewRequest("POST", baseURL+"/bookings/create", bytes.NewBuffer(body))
	req.Header.Set("Authorization", "Bearer "+userToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err = client.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	require.Equal(t, http.StatusCreated, resp.StatusCode)

	var bookingResp BookingResponse
	err = json.NewDecoder(resp.Body).Decode(&bookingResp)
	require.NoError(t, err)

	assert.Equal(t, slotID, bookingResp.Booking.SlotID)
	assert.Equal(t, "active", bookingResp.Booking.Status)
}

func TestE2E_CancelBooking(t *testing.T) {
	adminToken := getToken(t, "admin")
	userToken := getToken(t, "user")

	roomPayload := map[string]interface{}{
		"name": "Cancel Test Room",
	}
	body, _ := json.Marshal(roomPayload)

	req, _ := http.NewRequest("POST", baseURL+"/rooms/create", bytes.NewBuffer(body))
	req.Header.Set("Authorization", "Bearer "+adminToken)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	var roomResp RoomResponse
	json.NewDecoder(resp.Body).Decode(&roomResp)
	roomID := roomResp.Room.ID

	schedulePayload := map[string]interface{}{
		"roomId":     roomID,
		"daysOfWeek": []int{1, 2, 3, 4, 5, 6, 7},
		"startTime":  "10:00",
		"endTime":    "20:00",
	}
	body, _ = json.Marshal(schedulePayload)

	req, _ = http.NewRequest("POST", fmt.Sprintf("%s/rooms/%s/schedule/create", baseURL, roomID), bytes.NewBuffer(body))
	req.Header.Set("Authorization", "Bearer "+adminToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err = client.Do(req)
	require.NoError(t, err)
	resp.Body.Close()

	tomorrow := time.Now().UTC().Add(24 * time.Hour)
	tomorrowStr := tomorrow.Format("2006-01-02")

	req, _ = http.NewRequest("GET", fmt.Sprintf("%s/rooms/%s/slots/list?date=%s", baseURL, roomID, tomorrowStr), nil)
	req.Header.Set("Authorization", "Bearer "+userToken)

	resp, err = client.Do(req)
	require.NoError(t, err)

	var slotsResp SlotsResponse
	json.NewDecoder(resp.Body).Decode(&slotsResp)
	resp.Body.Close()

	require.NotEmpty(t, slotsResp.Slots)
	slotID := slotsResp.Slots[0].ID

	bookingPayload := map[string]interface{}{
		"slotId": slotID,
	}
	body, _ = json.Marshal(bookingPayload)

	req, _ = http.NewRequest("POST", baseURL+"/bookings/create", bytes.NewBuffer(body))
	req.Header.Set("Authorization", "Bearer "+userToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err = client.Do(req)
	require.NoError(t, err)

	var bookingResp BookingResponse
	json.NewDecoder(resp.Body).Decode(&bookingResp)
	resp.Body.Close()

	bookingID := bookingResp.Booking.ID

	req, _ = http.NewRequest("POST", fmt.Sprintf("%s/bookings/%s/cancel", baseURL, bookingID), nil)
	req.Header.Set("Authorization", "Bearer "+userToken)

	resp, err = client.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	require.Equal(t, http.StatusOK, resp.StatusCode)

	var cancelResp BookingResponse
	err = json.NewDecoder(resp.Body).Decode(&cancelResp)
	require.NoError(t, err)

	assert.Equal(t, "cancelled", cancelResp.Booking.Status)

	req, _ = http.NewRequest("POST", fmt.Sprintf("%s/bookings/%s/cancel", baseURL, bookingID), nil)
	req.Header.Set("Authorization", "Bearer "+userToken)

	resp, err = client.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	require.Equal(t, http.StatusOK, resp.StatusCode)

	var idempotentResp BookingResponse
	err = json.NewDecoder(resp.Body).Decode(&idempotentResp)
	require.NoError(t, err)

	assert.Equal(t, "cancelled", idempotentResp.Booking.Status)
}
