package repository

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/exerayy/avito-room-booking/internal/models"
	"github.com/google/uuid"
	"github.com/lib/pq"
)

type ScheduleRepository struct {
	db *DB
}

func NewScheduleRepository(db *DB) *ScheduleRepository {
	return &ScheduleRepository{db: db}
}

func (r *ScheduleRepository) Create(schedule *models.Schedule) error {
	query := `
		INSERT INTO schedules (id, room_id, days_of_week, start_time, end_time)
		VALUES ($1, $2, $3, $4, $5)
	`
	_, err := r.db.conn.Exec(query, schedule.ID, schedule.RoomID, pq.Array(schedule.DaysOfWeek), schedule.StartTime, schedule.EndTime)
	if err != nil {
		return fmt.Errorf("не удалось создать расписание: %w", err)
	}
	return nil
}

func (r *ScheduleRepository) GetByRoomID(roomID uuid.UUID) (*models.Schedule, error) {
	query := `SELECT id, room_id, days_of_week, start_time, end_time FROM schedules WHERE room_id = $1`

	var schedule models.Schedule
	var daysOfWeek pq.Int64Array
	err := r.db.conn.QueryRow(query, roomID).Scan(
		&schedule.ID, &schedule.RoomID, &daysOfWeek, &schedule.StartTime, &schedule.EndTime,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("не удалось получить расписание: %w", err)
	}

	schedule.DaysOfWeek = make([]int, len(daysOfWeek))
	for i, v := range daysOfWeek {
		schedule.DaysOfWeek[i] = int(v)
	}

	return &schedule, nil
}

func (r *ScheduleRepository) Exists(roomID uuid.UUID) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM schedules WHERE room_id = $1)`
	var exists bool
	err := r.db.conn.QueryRow(query, roomID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("не удалось проверить существование расписания: %w", err)
	}
	return exists, nil
}
