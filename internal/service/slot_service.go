package service

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/exerayy/avito-room-booking/internal/models"
	"github.com/google/uuid"
)

const timeLayout = "15:04"

type SlotRepositoryInterface interface {
	Create(slot *models.Slot) error
	GetByID(id uuid.UUID) (*models.Slot, error)
	GetAvailableByRoomAndDate(roomID uuid.UUID, date time.Time) ([]*models.Slot, error)
	GetByRoomAndTimeRange(roomID uuid.UUID, start, end time.Time) ([]*models.Slot, error)
}

type ScheduleRepositoryInterface interface {
	GetByRoomID(roomID uuid.UUID) (*models.Schedule, error)
}

type SlotService struct {
	log          *slog.Logger
	slotRepo     SlotRepositoryInterface
	scheduleRepo ScheduleRepositoryInterface
}

func NewSlotService(log *slog.Logger, slotRepo SlotRepositoryInterface, scheduleRepo ScheduleRepositoryInterface) *SlotService {
	return &SlotService{
		log:          log,
		slotRepo:     slotRepo,
		scheduleRepo: scheduleRepo,
	}
}

func (s *SlotService) GenerateSlotsForDate(roomID uuid.UUID, date time.Time) error {
	schedule, err := s.scheduleRepo.GetByRoomID(roomID)
	if err != nil {
		s.log.Error("не удалось получить расписание", "error", err)
		return fmt.Errorf("не удалось получить расписание: %w", err)
	}
	if schedule == nil {
		return nil
	}

	weekday := int(date.Weekday())
	if weekday == 0 {
		weekday = maxDaysOfWeek
	}

	isDayAvailable := false
	for _, day := range schedule.DaysOfWeek {
		if day == weekday {
			isDayAvailable = true
			break
		}
	}

	if !isDayAvailable {
		return nil
	}

	startTime, err := time.Parse(timeLayout, schedule.StartTime)
	if err != nil {
		s.log.Error("некорректное время начала", "error", err)
		return fmt.Errorf("некорректное время начала: %w", err)
	}

	endTime, err := time.Parse(timeLayout, schedule.EndTime)
	if err != nil {
		s.log.Error("некорректное время окончания", "error", err)
		return fmt.Errorf("некорректное время окончания: %w", err)
	}

	currentSlotStart := time.Date(date.Year(), date.Month(), date.Day(), startTime.Hour(), startTime.Minute(), 0, 0, time.UTC)
	endOfDay := time.Date(date.Year(), date.Month(), date.Day(), endTime.Hour(), endTime.Minute(), 0, 0, time.UTC)

	for currentSlotStart.Before(endOfDay) {
		slotEnd := currentSlotStart.Add(30 * time.Minute)
		if slotEnd.After(endOfDay) {
			break
		}

		slot := &models.Slot{
			ID:     uuid.New(),
			RoomID: roomID,
			Start:  currentSlotStart,
			End:    slotEnd,
		}

		if err := s.slotRepo.Create(slot); err != nil {
			s.log.Error("не удалось создать слот", "error", err)
			return fmt.Errorf("не удалось создать слот: %w", err)
		}

		currentSlotStart = slotEnd
	}

	return nil
}

func (s *SlotService) GetAvailableSlots(roomID uuid.UUID, date time.Time) ([]*models.Slot, error) {
	schedule, err := s.scheduleRepo.GetByRoomID(roomID)
	if err != nil {
		s.log.Error("не удалось получить расписание", "error", err)
		return nil, fmt.Errorf("не удалось получить расписание: %w", err)
	}
	if schedule == nil {
		return []*models.Slot{}, nil
	}

	if err := s.GenerateSlotsForDate(roomID, date); err != nil {
		s.log.Error("не удалось сгенерировать слоты", "error", err)
		return nil, fmt.Errorf("не удалось сгенерировать слоты: %w", err)
	}

	slots, err := s.slotRepo.GetAvailableByRoomAndDate(roomID, date)
	if err != nil {
		s.log.Error("не удалось получить доступные слоты", "error", err)
		return nil, fmt.Errorf("не удалось получить доступные слоты: %w", err)
	}

	if slots == nil {
		return []*models.Slot{}, nil
	}

	return slots, nil
}
