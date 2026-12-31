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

// getOneUserQuery returns the user matching where, or ErrUserNotFound.
// where is added directly to the SQL, so it must be a constant and never contain
// user input. Pass the value through arg, which where refers to as $1.
func (r *UserRepository) getOneUserQuery(ctx context.Context, where string, arg string) (*model.User, error) {
	var query = "SELECT id,email,hashed_password,name,created_at,last_login FROM users WHERE " + where
	var u model.User
	err := r.pool.QueryRow(ctx, query, arg).Scan(&u.ID, &u.Email, &u.HashedPassword, &u.Name, &u.CreatedAt, &u.LastLogin)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, repository.ErrUserNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("Failed to find user: %w", err)
	}
	return &u, nil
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
	return r.getOneUserQuery(ctx, "email=$1", email)
}

func (r *UserRepository) FindById(ctx context.Context, id string) (*model.User, error) {
	return r.getOneUserQuery(ctx, "id=$1", id)
}
