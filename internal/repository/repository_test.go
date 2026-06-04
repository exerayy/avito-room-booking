package repository

import (
	"database/sql"
	"testing"
	"time"

	"github.com/exerayy/avito-room-booking/internal/models"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"

	_ "github.com/lib/pq"
)

func setupTestDB(t *testing.T) *sql.DB {
	t.Skip("Integration tests require running PostgreSQL")
	return nil
}

func TestBookingRepository_Create(t *testing.T) {
	t.Skip("Integration test - requires database")
}

func TestBookingRepository_GetByID(t *testing.T) {
	t.Skip("Integration test - requires database")
}

func TestBookingRepository_Update(t *testing.T) {
	t.Skip("Integration test - requires database")
}

func TestBookingRepository_HasActiveBookingForSlot(t *testing.T) {
	t.Skip("Integration test - requires database")
}

func TestBookingRepository_ListAll(t *testing.T) {
	t.Skip("Integration test - requires database")
}

func TestBookingRepository_ListByUserFuture(t *testing.T) {
	t.Skip("Integration test - requires database")
}

func TestNewBookingRepository(t *testing.T) {
	db := &DB{}
	repo := NewBookingRepository(db)

	assert.NotNil(t, repo)
	assert.Equal(t, db, repo.db)
}

func TestNewRoomRepository(t *testing.T) {
	db := &DB{}
	repo := NewRoomRepository(db)

	assert.NotNil(t, repo)
	assert.Equal(t, db, repo.db)
}

func TestNewScheduleRepository(t *testing.T) {
	db := &DB{}
	repo := NewScheduleRepository(db)

	assert.NotNil(t, repo)
	assert.Equal(t, db, repo.db)
}

func TestNewSlotRepository(t *testing.T) {
	db := &DB{}
	repo := NewSlotRepository(db)

	assert.NotNil(t, repo)
	assert.Equal(t, db, repo.db)
}

func TestNewUserRepository(t *testing.T) {
	db := &DB{}
	repo := NewUserRepository(db)

	assert.NotNil(t, repo)
	assert.Equal(t, db, repo.db)
}

func TestModels_BookingStatus(t *testing.T) {
	assert.Equal(t, models.BookingStatus("active"), models.BookingStatusActive)
	assert.Equal(t, models.BookingStatus("cancelled"), models.BookingStatusCancelled)
}

func TestModels_Role(t *testing.T) {
	assert.Equal(t, models.Role("admin"), models.RoleAdmin)
	assert.Equal(t, models.Role("user"), models.RoleUser)
}

func TestModels_Booking(t *testing.T) {
	booking := models.Booking{
		ID:     uuid.New(),
		SlotID: uuid.New(),
		UserID: uuid.New(),
		Status: models.BookingStatusActive,
	}

	assert.NotEqual(t, uuid.Nil, booking.ID)
	assert.Equal(t, models.BookingStatusActive, booking.Status)
}

func TestModels_Room(t *testing.T) {
	description := "Test room"
	capacity := 10
	now := time.Now()

	room := models.Room{
		ID:          uuid.New(),
		Name:        "Conference Room",
		Description: &description,
		Capacity:    &capacity,
		CreatedAt:   &now,
	}

	assert.NotEqual(t, uuid.Nil, room.ID)
	assert.Equal(t, "Conference Room", room.Name)
	assert.Equal(t, &description, room.Description)
	assert.Equal(t, &capacity, room.Capacity)
}

func TestModels_Schedule(t *testing.T) {
	schedule := models.Schedule{
		ID:         uuid.New(),
		RoomID:     uuid.New(),
		DaysOfWeek: []int{1, 2, 3, 4, 5},
		StartTime:  "09:00",
		EndTime:    "18:00",
	}

	assert.NotEqual(t, uuid.Nil, schedule.ID)
	assert.Len(t, schedule.DaysOfWeek, 5)
	assert.Equal(t, "09:00", schedule.StartTime)
}

func TestModels_Slot(t *testing.T) {
	now := time.Now()

	slot := models.Slot{
		ID:     uuid.New(),
		RoomID: uuid.New(),
		Start:  now,
		End:    now.Add(30 * time.Minute),
	}

	assert.NotEqual(t, uuid.Nil, slot.ID)
	assert.True(t, slot.End.After(slot.Start))
}

func TestModels_User(t *testing.T) {
	now := time.Now()

	user := models.User{
		ID:        uuid.New(),
		Email:     "test@example.com",
		Password:  "hashed_password",
		Role:      models.RoleUser,
		CreatedAt: now,
	}

	assert.NotEqual(t, uuid.Nil, user.ID)
	assert.Equal(t, "test@example.com", user.Email)
	assert.Equal(t, models.RoleUser, user.Role)
}

func TestModels_Pagination(t *testing.T) {
	pagination := models.Pagination{
		Page:     1,
		PageSize: 20,
		Total:    100,
	}

	assert.Equal(t, 1, pagination.Page)
	assert.Equal(t, 20, pagination.PageSize)
	assert.Equal(t, 100, pagination.Total)
}
