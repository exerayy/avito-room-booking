package auth

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateToken(t *testing.T) {
	userID := uuid.New()
	role := "admin"
	secret := "test-secret"

	token, err := GenerateToken(userID, role, secret)

	require.NoError(t, err)
	assert.NotEmpty(t, token)
}

func TestValidateToken_Success(t *testing.T) {
	userID := uuid.New()
	role := "user"
	secret := "test-secret"

	token, err := GenerateToken(userID, role, secret)
	require.NoError(t, err)

	claims, err := ValidateToken(token, secret)

	require.NoError(t, err)
	assert.Equal(t, userID, claims.UserID)
	assert.Equal(t, role, claims.Role)
}

func TestValidateToken_InvalidSecret(t *testing.T) {
	userID := uuid.New()
	role := "admin"
	secret := "test-secret"

	token, err := GenerateToken(userID, role, secret)
	require.NoError(t, err)

	claims, err := ValidateToken(token, "wrong-secret")

	assert.Error(t, err)
	assert.Nil(t, claims)
}

func TestValidateToken_InvalidToken(t *testing.T) {
	secret := "test-secret"

	claims, err := ValidateToken("invalid.token.here", secret)

	assert.Error(t, err)
	assert.Nil(t, claims)
}

func TestValidateToken_ExpiredToken(t *testing.T) {
	userID := uuid.New()
	role := "user"
	secret := "test-secret"

	token, err := GenerateToken(userID, role, secret)
	require.NoError(t, err)

	claims, err := ValidateToken(token, secret)
	require.NoError(t, err)

	assert.True(t, claims.ExpiresAt.After(time.Now()))
}

func TestHashPassword(t *testing.T) {
	password := "mySecurePassword123"

	hash, err := HashPassword(password)

	require.NoError(t, err)
	assert.NotEmpty(t, hash)
	assert.NotEqual(t, password, hash)
}

func TestCheckPasswordHash_Success(t *testing.T) {
	password := "mySecurePassword123"

	hash, err := HashPassword(password)
	require.NoError(t, err)

	result := CheckPasswordHash(password, hash)

	assert.True(t, result)
}

func TestCheckPasswordHash_WrongPassword(t *testing.T) {
	password := "mySecurePassword123"
	wrongPassword := "wrongPassword"

	hash, err := HashPassword(password)
	require.NoError(t, err)

	result := CheckPasswordHash(wrongPassword, hash)

	assert.False(t, result)
}

func TestCheckPasswordHash_InvalidHash(t *testing.T) {
	password := "mySecurePassword123"
	invalidHash := "not-a-valid-bcrypt-hash"

	result := CheckPasswordHash(password, invalidHash)

	assert.False(t, result)
}
