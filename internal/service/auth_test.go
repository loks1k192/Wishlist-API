package service

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/wishlist/api/internal/domain"
)

func TestAuthService_Register_Success(t *testing.T) {
	users := newFakeUserRepo()
	svc := NewAuthService(users, fakeTokenIssuer{})

	res, err := svc.Register(context.Background(), "Foo@Example.com", "supersecret")
	require.NoError(t, err)
	require.NotNil(t, res.User)
	require.Equal(t, "foo@example.com", res.User.Email, "email must be lower-cased")
	require.NotEmpty(t, res.Token)
	require.NotEmpty(t, res.User.PasswordHash)
	require.NotEqual(t, "supersecret", res.User.PasswordHash, "password must be hashed")
}

func TestAuthService_Register_DuplicateEmail(t *testing.T) {
	users := newFakeUserRepo()
	svc := NewAuthService(users, fakeTokenIssuer{})

	_, err := svc.Register(context.Background(), "dup@example.com", "supersecret")
	require.NoError(t, err)

	_, err = svc.Register(context.Background(), "dup@example.com", "othersecret")
	require.ErrorIs(t, err, domain.ErrEmailAlreadyTaken)
}

func TestAuthService_Login_Success(t *testing.T) {
	users := newFakeUserRepo()
	svc := NewAuthService(users, fakeTokenIssuer{})

	_, err := svc.Register(context.Background(), "ok@example.com", "supersecret")
	require.NoError(t, err)

	res, err := svc.Login(context.Background(), "OK@example.com", "supersecret")
	require.NoError(t, err)
	require.Equal(t, "ok@example.com", res.User.Email)
	require.NotEmpty(t, res.Token)
}

func TestAuthService_Login_WrongPassword(t *testing.T) {
	users := newFakeUserRepo()
	svc := NewAuthService(users, fakeTokenIssuer{})
	_, err := svc.Register(context.Background(), "pw@example.com", "correct-horse")
	require.NoError(t, err)

	_, err = svc.Login(context.Background(), "pw@example.com", "wrong")
	require.ErrorIs(t, err, domain.ErrInvalidCredentials)
}

func TestAuthService_Login_UnknownEmail_ReturnsInvalidCredentials(t *testing.T) {
	users := newFakeUserRepo()
	svc := NewAuthService(users, fakeTokenIssuer{})

	_, err := svc.Login(context.Background(), "ghost@example.com", "whatever")
	// We must not leak "user not found" — always invalid creds.
	require.True(t, errors.Is(err, domain.ErrInvalidCredentials))
}
