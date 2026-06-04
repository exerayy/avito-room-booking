package repository

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/exerayy/avito-room-booking/internal/models"
	"github.com/google/uuid"
)

type RoomRepository struct {
	db *DB
}

func NewRoomRepository(db *DB) *RoomRepository {
	return &RoomRepository{db: db}
}

func (r *RoomRepository) Create(room *models.Room) error {
	query := `
		INSERT INTO rooms (id, name, description, capacity, created_at)
		VALUES ($1, $2, $3, $4, $5)
	`
	_, err := r.db.conn.Exec(query, room.ID, room.Name, room.Description, room.Capacity, room.CreatedAt)
	if err != nil {
		return fmt.Errorf("не удалось создать переговорку: %w", err)
	}
	return nil
}

func (r *RoomRepository) GetByID(id uuid.UUID) (*models.Room, error) {
	query := `SELECT id, name, description, capacity, created_at FROM rooms WHERE id = $1`

	var room models.Room
	err := r.db.conn.QueryRow(query, id).Scan(
		&room.ID, &room.Name, &room.Description, &room.Capacity, &room.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("не удалось получить переговорку: %w", err)
	}
	return &room, nil
}

func (r *RoomRepository) List() ([]*models.Room, error) {
	query := `SELECT id, name, description, capacity, created_at FROM rooms ORDER BY created_at DESC`

	rows, err := r.db.conn.Query(query)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить список переговорок: %w", err)
	}
	defer rows.Close()

	var rooms []*models.Room
	for rows.Next() {
		var room models.Room
		if err := rows.Scan(&room.ID, &room.Name, &room.Description, &room.Capacity, &room.CreatedAt); err != nil {
			return nil, fmt.Errorf("не удалось прочитать переговорку: %w", err)
		}
		rooms = append(rooms, &room)
	}

	return rooms, nil
}
