package service

import (
	"testing"

	"github.com/exerayy/avito-room-booking/internal/models"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

type mockRoomRepo struct {
	rooms map[uuid.UUID]*models.Room
}

func newMockRoomRepo() *mockRoomRepo {
	return &mockRoomRepo{
		rooms: make(map[uuid.UUID]*models.Room),
	}
}

func (m *mockRoomRepo) Create(room *models.Room) error {
	m.rooms[room.ID] = room
	return nil
}

func (m *mockRoomRepo) GetByID(id uuid.UUID) (*models.Room, error) {
	room, ok := m.rooms[id]
	if !ok {
		return nil, nil
	}
	return room, nil
}

func (m *mockRoomRepo) List() ([]*models.Room, error) {
	var rooms []*models.Room
	for _, room := range m.rooms {
		rooms = append(rooms, room)
	}
	return rooms, nil
}

type mockScheduleRepo struct {
	schedules map[uuid.UUID]*models.Schedule
}

func newMockScheduleRepo() *mockScheduleRepo {
	return &mockScheduleRepo{
		schedules: make(map[uuid.UUID]*models.Schedule),
	}
}

func (m *mockScheduleRepo) Create(schedule *models.Schedule) error {
	m.schedules[schedule.RoomID] = schedule
	return nil
}

func (m *mockScheduleRepo) GetByRoomID(roomID uuid.UUID) (*models.Schedule, error) {
	schedule, ok := m.schedules[roomID]
	if !ok {
		return nil, nil
	}
	return schedule, nil
}

func (m *mockScheduleRepo) Exists(roomID uuid.UUID) (bool, error) {
	_, exists := m.schedules[roomID]
	return exists, nil
}

func TestRoomService_CreateRoom(t *testing.T) {
	roomRepo := newMockRoomRepo()
	scheduleRepo := newMockScheduleRepo()
	service := NewRoomService(getLogger(), roomRepo, scheduleRepo)

	name := "Room Alpha"
	description := "Large room"
	capacity := 10

	room, err := service.CreateRoom(name, &description, &capacity)

	assert.NoError(t, err)
	assert.NotNil(t, room)
	assert.Equal(t, name, room.Name)
	assert.Equal(t, &description, room.Description)
	assert.Equal(t, &capacity, room.Capacity)
}

func TestRoomService_CreateSchedule(t *testing.T) {
	roomRepo := newMockRoomRepo()
	scheduleRepo := newMockScheduleRepo()
	service := NewRoomService(getLogger(), roomRepo, scheduleRepo)

	roomID := uuid.New()
	room := &models.Room{
		ID:   roomID,
		Name: "Test Room",
	}
	roomRepo.rooms[roomID] = room

	daysOfWeek := []int{1, 2, 3, 4, 5}
	startTime := "09:00"
	endTime := "18:00"

	schedule, err := service.CreateSchedule(roomID, daysOfWeek, startTime, endTime)

	assert.NoError(t, err)
	assert.NotNil(t, schedule)
	assert.Equal(t, roomID, schedule.RoomID)
	assert.Equal(t, daysOfWeek, schedule.DaysOfWeek)
	assert.Equal(t, startTime, schedule.StartTime)
	assert.Equal(t, endTime, schedule.EndTime)
}

func TestRoomService_CreateSchedule_RoomNotFound(t *testing.T) {
	roomRepo := newMockRoomRepo()
	scheduleRepo := newMockScheduleRepo()
	service := NewRoomService(getLogger(), roomRepo, scheduleRepo)

	roomID := uuid.New()
	daysOfWeek := []int{1, 2, 3}
	startTime := "09:00"
	endTime := "18:00"

	schedule, err := service.CreateSchedule(roomID, daysOfWeek, startTime, endTime)

	assert.Error(t, err)
	assert.Nil(t, schedule)
	assert.Equal(t, ErrRoomNotFound, err)
}

func TestRoomService_CreateSchedule_AlreadyExists(t *testing.T) {
	roomRepo := newMockRoomRepo()
	scheduleRepo := newMockScheduleRepo()
	service := NewRoomService(getLogger(), roomRepo, scheduleRepo)

	roomID := uuid.New()
	room := &models.Room{
		ID:   roomID,
		Name: "Test Room",
	}
	roomRepo.rooms[roomID] = room

	existingSchedule := &models.Schedule{
		ID:         uuid.New(),
		RoomID:     roomID,
		DaysOfWeek: []int{1, 2, 3},
		StartTime:  "09:00",
		EndTime:    "17:00",
	}
	scheduleRepo.schedules[roomID] = existingSchedule

	daysOfWeek := []int{1, 2, 3, 4, 5}
	startTime := "09:00"
	endTime := "18:00"

	schedule, err := service.CreateSchedule(roomID, daysOfWeek, startTime, endTime)

	assert.Error(t, err)
	assert.Nil(t, schedule)
	assert.Equal(t, ErrScheduleExists, err)
}

func TestRoomService_CreateSchedule_InvalidDaysOfWeek(t *testing.T) {
	roomRepo := newMockRoomRepo()
	scheduleRepo := newMockScheduleRepo()
	service := NewRoomService(getLogger(), roomRepo, scheduleRepo)

	roomID := uuid.New()
	room := &models.Room{
		ID:   roomID,
		Name: "Test Room",
	}
	roomRepo.rooms[roomID] = room

	daysOfWeek := []int{1, 2, 8}
	startTime := "09:00"
	endTime := "18:00"

	schedule, err := service.CreateSchedule(roomID, daysOfWeek, startTime, endTime)

	assert.Error(t, err)
	assert.Nil(t, schedule)
	assert.Equal(t, ErrInvalidDaysOfWeek, err)
}

func TestRoomService_ListRooms(t *testing.T) {
	roomRepo := newMockRoomRepo()
	scheduleRepo := newMockScheduleRepo()
	service := NewRoomService(getLogger(), roomRepo, scheduleRepo)

	room1 := &models.Room{
		ID:   uuid.New(),
		Name: "Room 1",
	}
	room2 := &models.Room{
		ID:   uuid.New(),
		Name: "Room 2",
	}
	roomRepo.rooms[room1.ID] = room1
	roomRepo.rooms[room2.ID] = room2

	rooms, err := service.ListRooms()

	assert.NoError(t, err)
	assert.NotNil(t, rooms)
	assert.Len(t, rooms, 2)
}

func TestRoomService_CreateRoom_WithNilFields(t *testing.T) {
	roomRepo := newMockRoomRepo()
	scheduleRepo := newMockScheduleRepo()
	service := NewRoomService(getLogger(), roomRepo, scheduleRepo)

	name := "Simple Room"

	room, err := service.CreateRoom(name, nil, nil)

	assert.NoError(t, err)
	assert.NotNil(t, room)
	assert.Equal(t, name, room.Name)
	assert.Nil(t, room.Description)
	assert.Nil(t, room.Capacity)
}

func TestRoomService_CreateSchedule_InvalidDay(t *testing.T) {
	roomRepo := newMockRoomRepo()
	scheduleRepo := newMockScheduleRepo()
	service := NewRoomService(getLogger(), roomRepo, scheduleRepo)

	roomID := uuid.New()
	room := &models.Room{
		ID:   roomID,
		Name: "Test Room",
	}
	roomRepo.rooms[roomID] = room

	daysOfWeek := []int{0}
	startTime := "09:00"
	endTime := "18:00"

	schedule, err := service.CreateSchedule(roomID, daysOfWeek, startTime, endTime)

	assert.Error(t, err)
	assert.Nil(t, schedule)
	assert.Equal(t, ErrInvalidDaysOfWeek, err)
}
