package service

import (
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/exerayy/avito-room-booking/internal/auth"
	"github.com/exerayy/avito-room-booking/internal/models"
	"github.com/google/uuid"
)

var (
	ErrEmailAlreadyExists = errors.New("email уже существует")
	ErrInvalidCredentials = errors.New("неверные учетные данные")
)

type UserRepository interface {
	Create(user *models.User) error
	GetByEmail(email string) (*models.User, error)
	GetByID(id uuid.UUID) (*models.User, error)
}

type AuthService struct {
	log       *slog.Logger
	userRepo  UserRepository
	jwtSecret string
}

func NewAuthService(log *slog.Logger, userRepo UserRepository, jwtSecret string) *AuthService {
	return &AuthService{
		log:       log,
		userRepo:  userRepo,
		jwtSecret: jwtSecret,
	}
}

func (s *AuthService) Register(email, password string, role models.Role) (*models.User, error) {
	existing, err := s.userRepo.GetByEmail(email)
	if err != nil {
		s.log.Error("не удалось проверить существующего пользователя", "error", err)
		return nil, fmt.Errorf("не удалось проверить существующего пользователя: %w", err)
	}
	if existing != nil {
		return nil, ErrEmailAlreadyExists
	}

	hashedPassword, err := auth.HashPassword(password)
	if err != nil {
		s.log.Error("не удалось захешировать пароль", "error", err)
		return nil, fmt.Errorf("не удалось захешировать пароль: %w", err)
	}

	user := &models.User{
		ID:        uuid.New(),
		Email:     email,
		Password:  hashedPassword,
		Role:      role,
		CreatedAt: time.Now().UTC(),
	}

	if err = s.userRepo.Create(user); err != nil {
		s.log.Error("не удалось создать пользователя", "error", err)
		return nil, fmt.Errorf("не удалось создать пользователя: %w", err)
	}

	return user, nil
}

func (s *AuthService) Login(email, password string) (string, error) {
	user, err := s.userRepo.GetByEmail(email)
	if err != nil {
		s.log.Error("не удалось получить пользователя", "error", err)
		return "", fmt.Errorf("не удалось получить пользователя: %w", err)
	}
	if user == nil {
		s.log.Error("user == nil неверные учетные данные", "error", ErrInvalidCredentials)
		return "", ErrInvalidCredentials
	}

	if !auth.CheckPasswordHash(password, user.Password) {
		s.log.Error("fail CheckPasswordHash() неверные учетные данные", "error", ErrInvalidCredentials)
		return "", ErrInvalidCredentials
	}

	token, err := auth.GenerateToken(user.ID, string(user.Role), s.jwtSecret)
	if err != nil {
		s.log.Error("не удалось сгенерировать токен", "error", err)
		return "", fmt.Errorf("не удалось сгенерировать токен: %w", err)
	}

	return token, nil
}
