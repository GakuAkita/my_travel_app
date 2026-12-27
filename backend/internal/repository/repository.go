package repository

import (
	"context"
	"errors"
	"my_travel_backend/internal/model"
	"time"
)

// ErrUserNotFound is returned when no user matches the lookup.
var ErrUserNotFound = errors.New("user not found")

type UserRepository interface {
	Create(ctx context.Context, email string, hashedPassword string) (*model.User, error)
	// FindByEmail returns ErrUserNotFound if no user has the email.
	FindByEmail(ctx context.Context, email string) (*model.User, error)
}

type SessionRepository interface {
	Create(ctx context.Context, tokenHash string, userID string, expiresAt time.Time) error

	Refresh(ctx context.Context, tokenHash string, expiresAt time.Time) error

	Delete(ctx context.Context, tokenHash string) error
}
