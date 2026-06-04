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
	minDaysOfWeek = 1
	maxDaysOfWeek = 7
)

var (
	ErrRoomNotFound      = errors.New("переговорка не найдена")
	ErrScheduleExists    = errors.New("расписание уже существует")
	ErrInvalidDaysOfWeek = errors.New("некорректные дни недели")
)

type RoomRepository interface {
	Create(room *models.Room) error
	GetByID(id uuid.UUID) (*models.Room, error)
	List() ([]*models.Room, error)
}

type ScheduleRepository interface {
	Create(schedule *models.Schedule) error
	GetByRoomID(roomID uuid.UUID) (*models.Schedule, error)
	Exists(roomID uuid.UUID) (bool, error)
}

type RoomService struct {
	log          *slog.Logger
	roomRepo     RoomRepository
	scheduleRepo ScheduleRepository
}

func NewRoomService(log *slog.Logger, roomRepo RoomRepository, scheduleRepo ScheduleRepository) *RoomService {
	return &RoomService{
		log:          log,
		roomRepo:     roomRepo,
		scheduleRepo: scheduleRepo,
	}
}

func (s *RoomService) CreateRoom(name string, description *string, capacity *int) (*models.Room, error) {
	room := &models.Room{
		ID:          uuid.New(),
		Name:        name,
		Description: description,
		Capacity:    capacity,
		CreatedAt:   timePtr(time.Now().UTC()),
	}

	if err := s.roomRepo.Create(room); err != nil {
		s.log.Error("не удалось создать переговорку", "error", err)
		return nil, fmt.Errorf("не удалось создать переговорку: %w", err)
	}

	return room, nil
}

func (s *RoomService) ListRooms() ([]*models.Room, error) {
	rooms, err := s.roomRepo.List()
	if err != nil {
		s.log.Error("не удалось получить список переговорок", "error", err)
		return nil, fmt.Errorf("не удалось получить список переговорок: %w", err)
	}

	if rooms == nil {
		return []*models.Room{}, nil
	}

	return rooms, nil
}

func (s *RoomService) CreateSchedule(roomID uuid.UUID, daysOfWeek []int, startTime, endTime string) (*models.Schedule, error) {
	room, err := s.roomRepo.GetByID(roomID)
	if err != nil {
		s.log.Error("не удалось получить переговорку", "error", err)
		return nil, fmt.Errorf("не удалось получить переговорку: %w", err)
	}
	if room == nil {
		s.log.Error(ErrRoomNotFound.Error())
		return nil, ErrRoomNotFound
	}

	for _, day := range daysOfWeek {
		if day < minDaysOfWeek || day > maxDaysOfWeek {
			s.log.Error(ErrInvalidDaysOfWeek.Error())
			return nil, ErrInvalidDaysOfWeek
		}
	}

	exists, err := s.scheduleRepo.Exists(roomID)
	if err != nil {
		s.log.Error("не удалось проверить расписание", "error", err)
		return nil, fmt.Errorf("не удалось проверить расписание: %w", err)
	}
	if exists {
		return nil, ErrScheduleExists
	}

	schedule := &models.Schedule{
		ID:         uuid.New(),
		RoomID:     roomID,
		DaysOfWeek: daysOfWeek,
		StartTime:  startTime,
		EndTime:    endTime,
	}

	if err := s.scheduleRepo.Create(schedule); err != nil {
		s.log.Error("не удалось создать расписание", "error", err)
		return nil, fmt.Errorf("не удалось создать расписание: %w", err)
	}

	return schedule, nil
}
