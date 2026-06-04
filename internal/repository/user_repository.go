package repository

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/exerayy/avito-room-booking/internal/models"
	"github.com/google/uuid"
)

type UserRepository struct {
	db *DB
}

func NewUserRepository(db *DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(user *models.User) error {
	query := `
		INSERT INTO users (id, email, password, role, created_at)
		VALUES ($1, $2, $3, $4, $5)
	`
	_, err := r.db.conn.Exec(query, user.ID, user.Email, user.Password, user.Role, user.CreatedAt)
	if err != nil {
		return fmt.Errorf("не удалось создать пользователя: %w", err)
	}
	return nil
}

func (r *UserRepository) GetByEmail(email string) (*models.User, error) {
	query := `SELECT id, email, password, role, created_at FROM users WHERE email = $1`

	var user models.User
	err := r.db.conn.QueryRow(query, email).Scan(
		&user.ID, &user.Email, &user.Password, &user.Role, &user.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("не удалось получить пользователя: %w", err)
	}
	return &user, nil
}

func (r *UserRepository) GetByID(id uuid.UUID) (*models.User, error) {
	query := `SELECT id, email, password, role, created_at FROM users WHERE id = $1`

	var user models.User
	err := r.db.conn.QueryRow(query, id).Scan(
		&user.ID, &user.Email, &user.Password, &user.Role, &user.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("не удалось получить пользователя: %w", err)
	}
	return &user, nil
}
