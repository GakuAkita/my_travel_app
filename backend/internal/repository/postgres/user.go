package postgres

import (
	"context"
	"errors"
	"fmt"
	"my_travel_backend/internal/model"
	"my_travel_backend/internal/repository"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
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

func (r *UserRepository) Create(ctx context.Context, email string, hashedPassword string) (*model.User, error) {
	const query = "INSERT INTO users (email, hashed_password) VALUES ($1,$2) RETURNING id, email, hashed_password, name, created_at, last_login"
	var u model.User
	err := r.pool.QueryRow(ctx, query, email, hashedPassword).Scan(&u.ID, &u.Email, &u.HashedPassword, &u.Name, &u.CreatedAt, &u.LastLogin)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" { //unique violation
			return nil, repository.ErrEmailTaken
		}
		return nil, fmt.Errorf("insert user: %w", err)
	}
	return &u, nil
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*model.User, error) {
	const query = "SELECT id,email,hashed_password,name,created_at,last_login FROM users WHERE email=$1"
	var u model.User
	err := r.pool.QueryRow(ctx, query, email).Scan(&u.ID, &u.Email, &u.HashedPassword, &u.Name, &u.CreatedAt, &u.LastLogin)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, repository.ErrUserNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find user by email: %w", err)
	}
	return &u, nil
}

func (r *UserRepository) FindById(ctx context.Context, id string) (*model.User, error) {
	return nil, errors.New("Not implemented")
}
