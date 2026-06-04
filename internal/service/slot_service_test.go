package service

import (
	"testing"
	"time"

	"github.com/exerayy/avito-room-booking/internal/models"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockSlotRepoForService struct {
	slots map[uuid.UUID]*models.Slot
}

func newMockSlotRepoForService() *mockSlotRepoForService {
	return &mockSlotRepoForService{
		slots: make(map[uuid.UUID]*models.Slot),
	}
}

func (m *mockSlotRepoForService) Create(slot *models.Slot) error {
	m.slots[slot.ID] = slot
	return nil
}

func (m *mockSlotRepoForService) GetByID(id uuid.UUID) (*models.Slot, error) {
	slot, ok := m.slots[id]
	if !ok {
		return nil, nil
	}
	return slot, nil
}

func (m *mockSlotRepoForService) GetAvailableByRoomAndDate(roomID uuid.UUID, date time.Time) ([]*models.Slot, error) {
	var slots []*models.Slot
	for _, slot := range m.slots {
		if slot.RoomID == roomID {
			slots = append(slots, slot)
		}
	}
	return slots, nil
}

func (m *mockSlotRepoForService) GetByRoomAndTimeRange(roomID uuid.UUID, start, end time.Time) ([]*models.Slot, error) {
	return nil, nil
}

type mockScheduleRepoForSlot struct {
	schedules map[uuid.UUID]*models.Schedule
}

func newMockScheduleRepoForSlot() *mockScheduleRepoForSlot {
	return &mockScheduleRepoForSlot{
		schedules: make(map[uuid.UUID]*models.Schedule),
	}
}

func (m *mockScheduleRepoForSlot) GetByRoomID(roomID uuid.UUID) (*models.Schedule, error) {
	schedule, ok := m.schedules[roomID]
	if !ok {
		return nil, nil
	}
	return schedule, nil
}

func TestSlotService_GenerateSlotsForDate(t *testing.T) {
	slotRepo := newMockSlotRepoForService()
	scheduleRepo := newMockScheduleRepoForSlot()
	service := NewSlotService(getLogger(), slotRepo, scheduleRepo)

	roomID := uuid.New()
	schedule := &models.Schedule{
		ID:         uuid.New(),
		RoomID:     roomID,
		DaysOfWeek: []int{1, 2, 3, 4, 5},
		StartTime:  "09:00",
		EndTime:    "11:00",
	}
	scheduleRepo.schedules[roomID] = schedule

	date := time.Date(2024, 6, 10, 0, 0, 0, 0, time.UTC) // Monday

	err := service.GenerateSlotsForDate(roomID, date)

	require.NoError(t, err)
	assert.NotEmpty(t, slotRepo.slots)
}

func TestSlotService_GenerateSlotsForDate_NoSchedule(t *testing.T) {
	slotRepo := newMockSlotRepoForService()
	scheduleRepo := newMockScheduleRepoForSlot()
	service := NewSlotService(getLogger(), slotRepo, scheduleRepo)

	roomID := uuid.New()
	date := time.Date(2024, 6, 10, 0, 0, 0, 0, time.UTC)

	err := service.GenerateSlotsForDate(roomID, date)

	require.NoError(t, err)
	assert.Empty(t, slotRepo.slots)
}

func TestSlotService_GenerateSlotsForDate_DayNotAvailable(t *testing.T) {
	slotRepo := newMockSlotRepoForService()
	scheduleRepo := newMockScheduleRepoForSlot()
	service := NewSlotService(getLogger(), slotRepo, scheduleRepo)

	roomID := uuid.New()
	schedule := &models.Schedule{
		ID:         uuid.New(),
		RoomID:     roomID,
		DaysOfWeek: []int{1, 2, 3, 4, 5},
		StartTime:  "09:00",
		EndTime:    "11:00",
	}
	scheduleRepo.schedules[roomID] = schedule

	date := time.Date(2024, 6, 15, 0, 0, 0, 0, time.UTC)

	err := service.GenerateSlotsForDate(roomID, date)

	require.NoError(t, err)
	assert.Empty(t, slotRepo.slots)
}

func TestSlotService_GetAvailableSlots(t *testing.T) {
	slotRepo := newMockSlotRepoForService()
	scheduleRepo := newMockScheduleRepoForSlot()
	service := NewSlotService(getLogger(), slotRepo, scheduleRepo)

	roomID := uuid.New()
	schedule := &models.Schedule{
		ID:         uuid.New(),
		RoomID:     roomID,
		DaysOfWeek: []int{1, 2, 3, 4, 5, 6, 7},
		StartTime:  "09:00",
		EndTime:    "10:00",
	}
	scheduleRepo.schedules[roomID] = schedule

	date := time.Date(2024, 6, 10, 0, 0, 0, 0, time.UTC)

	slots, err := service.GetAvailableSlots(roomID, date)

	require.NoError(t, err)
	assert.NotNil(t, slots)
}

func TestSlotService_GetAvailableSlots_NoSchedule(t *testing.T) {
	slotRepo := newMockSlotRepoForService()
	scheduleRepo := newMockScheduleRepoForSlot()
	service := NewSlotService(getLogger(), slotRepo, scheduleRepo)

	roomID := uuid.New()
	date := time.Date(2024, 6, 10, 0, 0, 0, 0, time.UTC)

	slots, err := service.GetAvailableSlots(roomID, date)

	require.NoError(t, err)
	assert.Empty(t, slots)
}

func TestSlotService_GenerateSlotsForDate_InvalidTimeFormat(t *testing.T) {
	slotRepo := newMockSlotRepoForService()
	scheduleRepo := newMockScheduleRepoForSlot()
	service := NewSlotService(getLogger(), slotRepo, scheduleRepo)

	roomID := uuid.New()
	schedule := &models.Schedule{
		ID:         uuid.New(),
		RoomID:     roomID,
		DaysOfWeek: []int{1, 2, 3, 4, 5},
		StartTime:  "invalid",
		EndTime:    "11:00",
	}
	scheduleRepo.schedules[roomID] = schedule

	date := time.Date(2024, 6, 10, 0, 0, 0, 0, time.UTC)

	err := service.GenerateSlotsForDate(roomID, date)

	assert.Error(t, err)
}

func TestSlotService_GetAvailableSlots_DayNotInSchedule(t *testing.T) {
	slotRepo := newMockSlotRepoForService()
	scheduleRepo := newMockScheduleRepoForSlot()
	service := NewSlotService(getLogger(), slotRepo, scheduleRepo)

	roomID := uuid.New()
	schedule := &models.Schedule{
		ID:         uuid.New(),
		RoomID:     roomID,
		DaysOfWeek: []int{1, 2, 3, 4, 5},
		StartTime:  "09:00",
		EndTime:    "10:00",
	}
	scheduleRepo.schedules[roomID] = schedule

	saturday := time.Date(2024, 6, 15, 0, 0, 0, 0, time.UTC)

	slots, err := service.GetAvailableSlots(roomID, saturday)

	require.NoError(t, err)
	assert.Empty(t, slots)
}
