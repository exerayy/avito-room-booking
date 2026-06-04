package service

import (
	"io"
	"log/slog"
	"testing"

	"github.com/exerayy/avito-room-booking/internal/models"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockUserRepo struct {
	users map[string]*models.User
}

func newMockUserRepo() *mockUserRepo {
	return &mockUserRepo{
		users: make(map[string]*models.User),
	}
}

func (m *mockUserRepo) Create(user *models.User) error {
	m.users[user.Email] = user
	return nil
}

func (m *mockUserRepo) GetByEmail(email string) (*models.User, error) {
	user, ok := m.users[email]
	if !ok {
		return nil, nil
	}
	return user, nil
}

func (m *mockUserRepo) GetByID(id uuid.UUID) (*models.User, error) {
	for _, user := range m.users {
		if user.ID == id {
			return user, nil
		}
	}
	return nil, nil
}

func getLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestAuthService_Register(t *testing.T) {
	userRepo := newMockUserRepo()
	service := NewAuthService(getLogger(), userRepo, "test-secret")

	user, err := service.Register("test@example.com", "password123", models.RoleUser)

	require.NoError(t, err)
	assert.NotNil(t, user)
	assert.Equal(t, "test@example.com", user.Email)
	assert.Equal(t, models.RoleUser, user.Role)
	assert.NotEmpty(t, user.Password)
	assert.NotEqual(t, "password123", user.Password)
}

func TestAuthService_Register_EmailExists(t *testing.T) {
	userRepo := newMockUserRepo()
	service := NewAuthService(getLogger(), userRepo, "test-secret")

	_, err := service.Register("test@example.com", "password123", models.RoleUser)
	require.NoError(t, err)

	user, err := service.Register("test@example.com", "password456", models.RoleAdmin)

	assert.Error(t, err)
	assert.Nil(t, user)
	assert.Equal(t, ErrEmailAlreadyExists, err)
}

func TestAuthService_Login_Success(t *testing.T) {
	userRepo := newMockUserRepo()
	service := NewAuthService(getLogger(), userRepo, "test-secret")

	_, err := service.Register("test@example.com", "password123", models.RoleUser)
	require.NoError(t, err)

	token, err := service.Login("test@example.com", "password123")

	require.NoError(t, err)
	assert.NotEmpty(t, token)
}

func TestAuthService_Login_InvalidEmail(t *testing.T) {
	userRepo := newMockUserRepo()
	service := NewAuthService(getLogger(), userRepo, "test-secret")

	token, err := service.Login("nonexistent@example.com", "password123")

	assert.Error(t, err)
	assert.Empty(t, token)
	assert.Equal(t, ErrInvalidCredentials, err)
}

func TestAuthService_Login_InvalidPassword(t *testing.T) {
	userRepo := newMockUserRepo()
	service := NewAuthService(getLogger(), userRepo, "test-secret")

	_, err := service.Register("test@example.com", "password123", models.RoleUser)
	require.NoError(t, err)

	token, err := service.Login("test@example.com", "wrongpassword")

	assert.Error(t, err)
	assert.Empty(t, token)
	assert.Equal(t, ErrInvalidCredentials, err)
}

func TestAuthService_Register_AdminRole(t *testing.T) {
	userRepo := newMockUserRepo()
	service := NewAuthService(getLogger(), userRepo, "test-secret")

	user, err := service.Register("admin@example.com", "adminpass", models.RoleAdmin)

	require.NoError(t, err)
	assert.NotNil(t, user)
	assert.Equal(t, models.RoleAdmin, user.Role)
}
