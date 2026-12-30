package postgres

import (
	"context"
	"errors"
	"my_travel_backend/internal/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

// sqlc can generate go code from SQL. It might be helpful. https://docs.sqlc.dev/en/latest/

type UserRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{
		pool: pool,
	}
}

func (r *UserRepository) Create(ctx context.Context, email string, password string) (*model.User, error) {
	return nil, errors.New("postgres: Create not implemented")
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*model.User, error) {
	return nil, errors.New("postgres: FindByEmail not implemented")
}

func (r *UserRepository) FindById(ctx context.Context, id string) (*model.User, error) {
	return nil, errors.New("Not implemented")
}
