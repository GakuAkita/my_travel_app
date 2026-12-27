package repository

import (
	"context"
	"my_travel_backend/internal/model"
)

type UserRepository interface {
	Create(ctx context.Context, email string, hashedPassword string) (*model.User, error)
}
