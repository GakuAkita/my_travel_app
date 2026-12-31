package repository

import (
	"context"
	"errors"
	"my_travel_backend/internal/model"
	"time"
)

// ErrUserNotFound is returned when no user matches the lookup.
var (
	ErrUserNotFound    = errors.New("user not found")
	ErrSessionNotFound = errors.New("session not found")
	ErrEmailTaken      = errors.New("email already exists")
)

type IUserRepository interface {
	Create(ctx context.Context, email string, hashedPassword string) (*model.User, error)
	// FindByEmail returns ErrUserNotFound if no user has the email.
	FindByEmail(ctx context.Context, email string) (*model.User, error)

	FindById(ctx context.Context, id string) (*model.User, error)
}

type ISessionRepository interface {
	Create(ctx context.Context, tokenHash string, userID string, expiresAt time.Time) error

	Refresh(ctx context.Context, tokenHash string, expiresAt time.Time) (string, error)

	// Delete removes the session. Deleting a session that doesn't exist is not an error.
	Delete(ctx context.Context, tokenHash string) error
}
