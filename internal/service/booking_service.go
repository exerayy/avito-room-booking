package service

import (
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/exerayy/avito-room-booking/internal/models"
	"github.com/google/uuid"
)

const (
	defaultPage     = 1
	defaultPageSize = 20

	minPage     = 1
	minPageSize = 1
	maxPageSize = 100
)

var (
	ErrSlotNotFound      = errors.New("слот не найден")
	ErrSlotAlreadyBooked = errors.New("слот уже забронирован")
	ErrSlotInPast        = errors.New("нельзя забронировать слот в прошлом")
	ErrBookingNotFound   = errors.New("бронь не найдена")
	ErrNotOwner          = errors.New("не владелец брони")
)

type BookingRepository interface {
	Create(booking *models.Booking) error
	GetByID(id uuid.UUID) (*models.Booking, error)
	Update(booking *models.Booking) error
	HasActiveBookingForSlot(slotID uuid.UUID) (bool, error)
	ListAll(page, pageSize int) ([]*models.Booking, int, error)
	ListByUserFuture(userID uuid.UUID) ([]*models.Booking, error)
}

type SlotRepository interface {
	GetByID(id uuid.UUID) (*models.Slot, error)
}

type BookingService struct {
	log         *slog.Logger
	bookingRepo BookingRepository
	slotRepo    SlotRepository
}

func NewBookingService(log *slog.Logger, bookingRepo BookingRepository, slotRepo SlotRepository) *BookingService {
	return &BookingService{
		log:         log,
		bookingRepo: bookingRepo,
		slotRepo:    slotRepo,
	}
}

func (s *BookingService) CreateBooking(userID, slotID uuid.UUID, createConferenceLink bool) (*models.Booking, error) {
	slot, err := s.slotRepo.GetByID(slotID)
	if err != nil {
		s.log.Error("не удалось получить слот", "error", err)
		return nil, fmt.Errorf("не удалось получить слот: %w", err)
	}
	if slot == nil {
		s.log.Error("слот не найден", "error", ErrSlotNotFound)
		return nil, ErrSlotNotFound
	}

	if slot.Start.Before(time.Now().UTC()) {
		s.log.Error("нельзя забронировать слот в прошлом", "error", ErrSlotInPast)
		return nil, ErrSlotInPast
	}

	hasActive, err := s.bookingRepo.HasActiveBookingForSlot(slotID)
	if err != nil {
		s.log.Error("не удалось проверить активную бронь", "error", err)
		return nil, fmt.Errorf("не удалось проверить активную бронь: %w", err)
	}
	if hasActive {
		s.log.Error("слот уже занят")
		return nil, ErrSlotAlreadyBooked
	}

	booking := &models.Booking{
		ID:        uuid.New(),
		SlotID:    slotID,
		UserID:    userID,
		Status:    models.BookingStatusActive,
		CreatedAt: timePtr(time.Now().UTC()),
	}

	if createConferenceLink {
		link := fmt.Sprintf("https://conference.example.com/%s", booking.ID.String())
		booking.ConferenceLink = &link
	}

	if err := s.bookingRepo.Create(booking); err != nil {
		s.log.Error("не удалось создать бронь", "error", err)
		return nil, fmt.Errorf("не удалось создать бронь: %w", err)
	}

	return booking, nil
}

func (s *BookingService) CancelBooking(bookingID, userID uuid.UUID) (*models.Booking, error) {
	booking, err := s.bookingRepo.GetByID(bookingID)
	if err != nil {
		s.log.Error("не удалось получить бронь", "error", err)
		return nil, fmt.Errorf("не удалось получить бронь: %w", err)
	}
	if booking == nil {
		s.log.Error("бронь не найдена", "error", ErrBookingNotFound)
		return nil, ErrBookingNotFound
	}

	if booking.UserID != userID {
		s.log.Error(ErrNotOwner.Error())
		return nil, ErrNotOwner
	}

	if booking.Status == models.BookingStatusCancelled {
		return booking, nil
	}

	booking.Status = models.BookingStatusCancelled
	if err := s.bookingRepo.Update(booking); err != nil {
		s.log.Error("не удалось обновить бронь", "error", err)
		return nil, fmt.Errorf("не удалось обновить бронь: %w", err)
	}

	return booking, nil
}

func (s *BookingService) ListAll(page, pageSize int) ([]*models.Booking, *models.Pagination, error) {
	if page < minPage {
		page = defaultPage
	}
	if pageSize < minPageSize || pageSize > maxPageSize {
		pageSize = defaultPageSize
	}

	bookings, total, err := s.bookingRepo.ListAll(page, pageSize)
	if err != nil {
		s.log.Error("не удалось получить список броней", "error", err)
		return nil, nil, fmt.Errorf("не удалось получить список броней: %w", err)
	}

	pagination := &models.Pagination{
		Page:     page,
		PageSize: pageSize,
		Total:    total,
	}

	if bookings == nil {
		bookings = []*models.Booking{}
	}

	return bookings, pagination, nil
}

func (s *BookingService) ListByUserFuture(userID uuid.UUID) ([]*models.Booking, error) {
	bookings, err := s.bookingRepo.ListByUserFuture(userID)
	if err != nil {
		s.log.Error("не удалось получить список броней пользователя", "error", err)
		return nil, fmt.Errorf("не удалось получить список броней пользователя: %w", err)
	}

	if bookings == nil {
		return []*models.Booking{}, nil
	}

	return bookings, nil
}
