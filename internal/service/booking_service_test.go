package service

import (
	"testing"
	"time"

	"github.com/exerayy/avito-room-booking/internal/models"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

type mockBookingRepo struct {
	bookings     map[uuid.UUID]*models.Booking
	slotBookings map[uuid.UUID]bool
	createErr    error
	updateErr    error
	hasActiveErr error
}

func newMockBookingRepo() *mockBookingRepo {
	return &mockBookingRepo{
		bookings:     make(map[uuid.UUID]*models.Booking),
		slotBookings: make(map[uuid.UUID]bool),
	}
}

func (m *mockBookingRepo) Create(booking *models.Booking) error {
	if m.createErr != nil {
		return m.createErr
	}
	m.bookings[booking.ID] = booking
	if booking.Status == models.BookingStatusActive {
		m.slotBookings[booking.SlotID] = true
	}
	return nil
}

func (m *mockBookingRepo) GetByID(id uuid.UUID) (*models.Booking, error) {
	booking, ok := m.bookings[id]
	if !ok {
		return nil, nil
	}
	return booking, nil
}

func (m *mockBookingRepo) Update(booking *models.Booking) error {
	if m.updateErr != nil {
		return m.updateErr
	}
	m.bookings[booking.ID] = booking
	if booking.Status == models.BookingStatusCancelled {
		delete(m.slotBookings, booking.SlotID)
	}
	return nil
}

func (m *mockBookingRepo) HasActiveBookingForSlot(slotID uuid.UUID) (bool, error) {
	if m.hasActiveErr != nil {
		return false, m.hasActiveErr
	}
	return m.slotBookings[slotID], nil
}

func (m *mockBookingRepo) ListAll(page, pageSize int) ([]*models.Booking, int, error) {
	var bookings []*models.Booking
	for _, b := range m.bookings {
		bookings = append(bookings, b)
	}
	return bookings, len(bookings), nil
}

func (m *mockBookingRepo) ListByUserFuture(userID uuid.UUID) ([]*models.Booking, error) {
	var bookings []*models.Booking
	for _, b := range m.bookings {
		if b.UserID == userID {
			bookings = append(bookings, b)
		}
	}
	return bookings, nil
}

type mockSlotRepo struct {
	slots map[uuid.UUID]*models.Slot
}

func newMockSlotRepo() *mockSlotRepo {
	return &mockSlotRepo{
		slots: make(map[uuid.UUID]*models.Slot),
	}
}

func (m *mockSlotRepo) GetByID(id uuid.UUID) (*models.Slot, error) {
	slot, ok := m.slots[id]
	if !ok {
		return nil, nil
	}
	return slot, nil
}

func (m *mockSlotRepo) Create(slot *models.Slot) error {
	m.slots[slot.ID] = slot
	return nil
}

func (m *mockSlotRepo) GetAvailableByRoomAndDate(roomID uuid.UUID, date time.Time) ([]*models.Slot, error) {
	return nil, nil
}

func (m *mockSlotRepo) GetByRoomAndTimeRange(roomID uuid.UUID, start, end time.Time) ([]*models.Slot, error) {
	return nil, nil
}

func TestBookingService_CreateBooking(t *testing.T) {
	bookingRepo := newMockBookingRepo()
	slotRepo := newMockSlotRepo()
	service := NewBookingService(getLogger(), bookingRepo, slotRepo)

	futureTime := time.Now().UTC().Add(2 * time.Hour)
	slotID := uuid.New()
	slot := &models.Slot{
		ID:     slotID,
		RoomID: uuid.New(),
		Start:  futureTime,
		End:    futureTime.Add(30 * time.Minute),
	}
	slotRepo.slots[slotID] = slot

	userID := uuid.New()

	booking, err := service.CreateBooking(userID, slotID, false)

	assert.NoError(t, err)
	assert.NotNil(t, booking)
	assert.Equal(t, userID, booking.UserID)
	assert.Equal(t, slotID, booking.SlotID)
	assert.Equal(t, models.BookingStatusActive, booking.Status)
}

func TestBookingService_CreateBooking_SlotNotFound(t *testing.T) {
	bookingRepo := newMockBookingRepo()
	slotRepo := newMockSlotRepo()
	service := NewBookingService(getLogger(), bookingRepo, slotRepo)

	userID := uuid.New()
	slotID := uuid.New()

	booking, err := service.CreateBooking(userID, slotID, false)

	assert.Error(t, err)
	assert.Nil(t, booking)
	assert.Equal(t, ErrSlotNotFound, err)
}

func TestBookingService_CreateBooking_SlotInPast(t *testing.T) {
	bookingRepo := newMockBookingRepo()
	slotRepo := newMockSlotRepo()
	service := NewBookingService(getLogger(), bookingRepo, slotRepo)

	pastTime := time.Now().UTC().Add(-2 * time.Hour)
	slotID := uuid.New()
	slot := &models.Slot{
		ID:     slotID,
		RoomID: uuid.New(),
		Start:  pastTime,
		End:    pastTime.Add(30 * time.Minute),
	}
	slotRepo.slots[slotID] = slot

	userID := uuid.New()

	booking, err := service.CreateBooking(userID, slotID, false)

	assert.Error(t, err)
	assert.Nil(t, booking)
	assert.Equal(t, ErrSlotInPast, err)
}

func TestBookingService_CreateBooking_SlotAlreadyBooked(t *testing.T) {
	bookingRepo := newMockBookingRepo()
	slotRepo := newMockSlotRepo()
	service := NewBookingService(getLogger(), bookingRepo, slotRepo)

	futureTime := time.Now().UTC().Add(2 * time.Hour)
	slotID := uuid.New()
	slot := &models.Slot{
		ID:     slotID,
		RoomID: uuid.New(),
		Start:  futureTime,
		End:    futureTime.Add(30 * time.Minute),
	}
	slotRepo.slots[slotID] = slot
	bookingRepo.slotBookings[slotID] = true

	userID := uuid.New()

	booking, err := service.CreateBooking(userID, slotID, false)

	assert.Error(t, err)
	assert.Nil(t, booking)
	assert.Equal(t, ErrSlotAlreadyBooked, err)
}

func TestBookingService_CancelBooking(t *testing.T) {
	bookingRepo := newMockBookingRepo()
	slotRepo := newMockSlotRepo()
	service := NewBookingService(getLogger(), bookingRepo, slotRepo)

	userID := uuid.New()
	bookingID := uuid.New()
	booking := &models.Booking{
		ID:     bookingID,
		SlotID: uuid.New(),
		UserID: userID,
		Status: models.BookingStatusActive,
	}
	bookingRepo.bookings[bookingID] = booking

	cancelledBooking, err := service.CancelBooking(bookingID, userID)

	assert.NoError(t, err)
	assert.NotNil(t, cancelledBooking)
	assert.Equal(t, models.BookingStatusCancelled, cancelledBooking.Status)
}

func TestBookingService_CancelBooking_Idempotent(t *testing.T) {
	bookingRepo := newMockBookingRepo()
	slotRepo := newMockSlotRepo()
	service := NewBookingService(getLogger(), bookingRepo, slotRepo)

	userID := uuid.New()
	bookingID := uuid.New()
	booking := &models.Booking{
		ID:     bookingID,
		SlotID: uuid.New(),
		UserID: userID,
		Status: models.BookingStatusCancelled,
	}
	bookingRepo.bookings[bookingID] = booking

	cancelledBooking, err := service.CancelBooking(bookingID, userID)

	assert.NoError(t, err)
	assert.NotNil(t, cancelledBooking)
	assert.Equal(t, models.BookingStatusCancelled, cancelledBooking.Status)
}

func TestBookingService_CancelBooking_NotOwner(t *testing.T) {
	bookingRepo := newMockBookingRepo()
	slotRepo := newMockSlotRepo()
	service := NewBookingService(getLogger(), bookingRepo, slotRepo)

	ownerID := uuid.New()
	otherUserID := uuid.New()
	bookingID := uuid.New()
	booking := &models.Booking{
		ID:     bookingID,
		SlotID: uuid.New(),
		UserID: ownerID,
		Status: models.BookingStatusActive,
	}
	bookingRepo.bookings[bookingID] = booking

	cancelledBooking, err := service.CancelBooking(bookingID, otherUserID)

	assert.Error(t, err)
	assert.Nil(t, cancelledBooking)
	assert.Equal(t, ErrNotOwner, err)
}

func TestBookingService_ListAll(t *testing.T) {
	bookingRepo := newMockBookingRepo()
	slotRepo := newMockSlotRepo()
	service := NewBookingService(getLogger(), bookingRepo, slotRepo)

	bookings, pagination, err := service.ListAll(1, 20)

	assert.NoError(t, err)
	assert.NotNil(t, bookings)
	assert.NotNil(t, pagination)
}

func TestBookingService_ListByUserFuture(t *testing.T) {
	bookingRepo := newMockBookingRepo()
	slotRepo := newMockSlotRepo()
	service := NewBookingService(getLogger(), bookingRepo, slotRepo)

	userID := uuid.New()

	bookings, err := service.ListByUserFuture(userID)

	assert.NoError(t, err)
	assert.NotNil(t, bookings)
}

func TestBookingService_CreateBooking_WithConferenceLink(t *testing.T) {
	bookingRepo := newMockBookingRepo()
	slotRepo := newMockSlotRepo()
	service := NewBookingService(getLogger(), bookingRepo, slotRepo)

	futureTime := time.Now().UTC().Add(2 * time.Hour)
	slotID := uuid.New()
	slot := &models.Slot{
		ID:     slotID,
		RoomID: uuid.New(),
		Start:  futureTime,
		End:    futureTime.Add(30 * time.Minute),
	}
	slotRepo.slots[slotID] = slot

	userID := uuid.New()

	booking, err := service.CreateBooking(userID, slotID, true)

	assert.NoError(t, err)
	assert.NotNil(t, booking)
	assert.NotNil(t, booking.ConferenceLink)
	assert.Contains(t, *booking.ConferenceLink, "https://conference.example.com/")
}

func TestBookingService_CancelBooking_NotFound(t *testing.T) {
	bookingRepo := newMockBookingRepo()
	slotRepo := newMockSlotRepo()
	service := NewBookingService(getLogger(), bookingRepo, slotRepo)

	userID := uuid.New()
	bookingID := uuid.New()

	cancelledBooking, err := service.CancelBooking(bookingID, userID)

	assert.Error(t, err)
	assert.Nil(t, cancelledBooking)
	assert.Equal(t, ErrBookingNotFound, err)
}

func TestBookingService_ListAll_WithData(t *testing.T) {
	bookingRepo := newMockBookingRepo()
	slotRepo := newMockSlotRepo()
	service := NewBookingService(getLogger(), bookingRepo, slotRepo)

	booking1 := &models.Booking{
		ID:     uuid.New(),
		SlotID: uuid.New(),
		UserID: uuid.New(),
		Status: models.BookingStatusActive,
	}
	booking2 := &models.Booking{
		ID:     uuid.New(),
		SlotID: uuid.New(),
		UserID: uuid.New(),
		Status: models.BookingStatusCancelled,
	}
	bookingRepo.bookings[booking1.ID] = booking1
	bookingRepo.bookings[booking2.ID] = booking2

	bookings, pagination, err := service.ListAll(1, 20)

	assert.NoError(t, err)
	assert.NotNil(t, bookings)
	assert.Len(t, bookings, 2)
	assert.NotNil(t, pagination)
	assert.Equal(t, 1, pagination.Page)
	assert.Equal(t, 20, pagination.PageSize)
	assert.Equal(t, 2, pagination.Total)
}

func TestBookingService_ListByUserFuture_WithData(t *testing.T) {
	bookingRepo := newMockBookingRepo()
	slotRepo := newMockSlotRepo()
	service := NewBookingService(getLogger(), bookingRepo, slotRepo)

	userID := uuid.New()
	otherUserID := uuid.New()

	booking1 := &models.Booking{
		ID:     uuid.New(),
		SlotID: uuid.New(),
		UserID: userID,
		Status: models.BookingStatusActive,
	}
	booking2 := &models.Booking{
		ID:     uuid.New(),
		SlotID: uuid.New(),
		UserID: otherUserID,
		Status: models.BookingStatusActive,
	}
	bookingRepo.bookings[booking1.ID] = booking1
	bookingRepo.bookings[booking2.ID] = booking2

	bookings, err := service.ListByUserFuture(userID)

	assert.NoError(t, err)
	assert.NotNil(t, bookings)
	assert.Len(t, bookings, 1)
	assert.Equal(t, userID, bookings[0].UserID)
}
