package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// StubRepo - fake/stub репозитория для тестирования без БД
type StubRepo struct {
	users map[string]User
}

func (r StubRepo) ByEmail(email string) (User, error) {
	user, ok := r.users[email]
	if !ok {
		return User{}, ErrNotFound
	}
	return user, nil
}

// TestService_FindIDByEmail_Success - успешный поиск
func TestService_FindIDByEmail_Success(t *testing.T) {
	stubRepo := StubRepo{
		users: map[string]User{
			"alice@example.com": {ID: 1, Email: "alice@example.com"},
		},
	}

	service := New(stubRepo)
	id, err := service.FindIDByEmail("alice@example.com")

	require.NoError(t, err)
	assert.Equal(t, int64(1), id)
}

// TestService_FindIDByEmail_NotFound - пользователь не найден
func TestService_FindIDByEmail_NotFound(t *testing.T) {
	stubRepo := StubRepo{
		users: map[string]User{
			"alice@example.com": {ID: 1, Email: "alice@example.com"},
		},
	}

	service := New(stubRepo)
	id, err := service.FindIDByEmail("notfound@example.com")

	assert.Error(t, err)
	assert.ErrorIs(t, err, ErrNotFound)
	assert.Equal(t, int64(0), id)
}
