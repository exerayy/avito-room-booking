package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/exerayy/avito-room-booking/internal/models"
	"github.com/google/uuid"
)

type BookingRepository struct {
	db *DB
}

func NewBookingRepository(db *DB) *BookingRepository {
	return &BookingRepository{db: db}
}

func (r *BookingRepository) Create(booking *models.Booking) error {
	query := `
		INSERT INTO bookings (id, slot_id, user_id, status, conference_link, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	_, err := r.db.conn.Exec(query, booking.ID, booking.SlotID, booking.UserID, booking.Status, booking.ConferenceLink, booking.CreatedAt)
	if err != nil {
		return fmt.Errorf("не удалось создать бронь: %w", err)
	}
	return nil
}

func (r *BookingRepository) GetByID(id uuid.UUID) (*models.Booking, error) {
	query := `SELECT id, slot_id, user_id, status, conference_link, created_at FROM bookings WHERE id = $1`

	var booking models.Booking
	err := r.db.conn.QueryRow(query, id).Scan(
		&booking.ID, &booking.SlotID, &booking.UserID, &booking.Status, &booking.ConferenceLink, &booking.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("не удалось получить бронь: %w", err)
	}
	return &booking, nil
}

func (r *BookingRepository) Update(booking *models.Booking) error {
	query := `
		UPDATE bookings
		SET status = $2, conference_link = $3
		WHERE id = $1
	`
	_, err := r.db.conn.Exec(query, booking.ID, booking.Status, booking.ConferenceLink)
	if err != nil {
		return fmt.Errorf("не удалось обновить бронь: %w", err)
	}
	return nil
}

func (r *BookingRepository) HasActiveBookingForSlot(slotID uuid.UUID) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM bookings WHERE slot_id = $1 AND status = 'active')`
	var exists bool
	err := r.db.conn.QueryRow(query, slotID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("не удалось проверить активную бронь: %w", err)
	}
	return exists, nil
}

func (r *BookingRepository) ListAll(page, pageSize int) ([]*models.Booking, int, error) {
	offset := (page - 1) * pageSize

	countQuery := `SELECT COUNT(*) FROM bookings`
	var total int
	if err := r.db.conn.QueryRow(countQuery).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("не удалось подсчитать брони: %w", err)
	}

	query := `
		SELECT id, slot_id, user_id, status, conference_link, created_at
		FROM bookings
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := r.db.conn.Query(query, pageSize, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("не удалось получить список броней: %w", err)
	}
	defer rows.Close()

	var bookings []*models.Booking
	for rows.Next() {
		var booking models.Booking
		if err := rows.Scan(&booking.ID, &booking.SlotID, &booking.UserID, &booking.Status, &booking.ConferenceLink, &booking.CreatedAt); err != nil {
			return nil, 0, fmt.Errorf("не удалось прочитать бронь: %w", err)
		}
		bookings = append(bookings, &booking)
	}

	return bookings, total, nil
}

func (r *BookingRepository) ListByUserFuture(userID uuid.UUID) ([]*models.Booking, error) {
	now := time.Now().UTC()

	query := `
		SELECT b.id, b.slot_id, b.user_id, b.status, b.conference_link, b.created_at
		FROM bookings b
		JOIN slots s ON b.slot_id = s.id
		WHERE b.user_id = $1 AND s.start_time >= $2
		ORDER BY s.start_time
	`

	rows, err := r.db.conn.Query(query, userID, now)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить список броней пользователя: %w", err)
	}
	defer rows.Close()

	var bookings []*models.Booking
	for rows.Next() {
		var booking models.Booking
		if err := rows.Scan(&booking.ID, &booking.SlotID, &booking.UserID, &booking.Status, &booking.ConferenceLink, &booking.CreatedAt); err != nil {
			return nil, fmt.Errorf("не удалось прочитать бронь: %w", err)
		}
		bookings = append(bookings, &booking)
	}

	return bookings, nil
}
