package postgres

import (
	"context"
	"my_travel_backend/internal/model"
)

type UserRepository struct {
}

func NewUserRepository() *UserRepository {
	return &UserRepository{}
}

func (r *UserRepository) Create(ctx context.Context, email string, password string) (model.User, error) {
	return model.User{}, nil
}
