package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/exerayy/avito-room-booking/internal/models"
	"github.com/google/uuid"
)

type SlotRepository struct {
	db *DB
}

func NewSlotRepository(db *DB) *SlotRepository {
	return &SlotRepository{db: db}
}

func (r *SlotRepository) Create(slot *models.Slot) error {
	query := `
		INSERT INTO slots (id, room_id, start_time, end_time)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (room_id, start_time) DO NOTHING
	`
	_, err := r.db.conn.Exec(query, slot.ID, slot.RoomID, slot.Start, slot.End)
	if err != nil {
		return fmt.Errorf("не удалось создать слот: %w", err)
	}
	return nil
}

func (r *SlotRepository) GetByID(id uuid.UUID) (*models.Slot, error) {
	query := `SELECT id, room_id, start_time, end_time FROM slots WHERE id = $1`

	var slot models.Slot
	err := r.db.conn.QueryRow(query, id).Scan(&slot.ID, &slot.RoomID, &slot.Start, &slot.End)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("не удалось получить слот: %w", err)
	}
	return &slot, nil
}

func (r *SlotRepository) GetAvailableByRoomAndDate(roomID uuid.UUID, date time.Time) ([]*models.Slot, error) {
	startOfDay := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	endOfDay := startOfDay.Add(24 * time.Hour)

	query := `
		SELECT s.id, s.room_id, s.start_time, s.end_time
		FROM slots s
		WHERE s.room_id = $1
		  AND s.start_time >= $2
		  AND s.start_time < $3
		  AND NOT EXISTS (
			SELECT 1 FROM bookings b
			WHERE b.slot_id = s.id AND b.status = 'active'
		  )
		ORDER BY s.start_time
	`

	rows, err := r.db.conn.Query(query, roomID, startOfDay, endOfDay)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить доступные слоты: %w", err)
	}
	defer rows.Close()

	var slots []*models.Slot
	for rows.Next() {
		var slot models.Slot
		if err := rows.Scan(&slot.ID, &slot.RoomID, &slot.Start, &slot.End); err != nil {
			return nil, fmt.Errorf("не удалось прочитать слот: %w", err)
		}
		slots = append(slots, &slot)
	}

	return slots, nil
}

func (r *SlotRepository) GetByRoomAndTimeRange(roomID uuid.UUID, start, end time.Time) ([]*models.Slot, error) {
	query := `
		SELECT id, room_id, start_time, end_time
		FROM slots
		WHERE room_id = $1 AND start_time >= $2 AND start_time < $3
		ORDER BY start_time
	`

	rows, err := r.db.conn.Query(query, roomID, start, end)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить слоты: %w", err)
	}
	defer rows.Close()

	var slots []*models.Slot
	for rows.Next() {
		var slot models.Slot
		if err := rows.Scan(&slot.ID, &slot.RoomID, &slot.Start, &slot.End); err != nil {
			return nil, fmt.Errorf("не удалось прочитать слот: %w", err)
		}
		slots = append(slots, &slot)
	}

	return slots, nil
}
