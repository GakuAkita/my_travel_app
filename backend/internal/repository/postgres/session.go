package postgres

import (
	"context"
	"errors"
	"fmt"
	"my_travel_backend/internal/repository"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type SessionRepository struct {
	pool *pgxpool.Pool
}

func NewSessionRepository(pool *pgxpool.Pool) *SessionRepository {
	return &SessionRepository{pool}
}

func (r *SessionRepository) Create(ctx context.Context, tokenHash string, userID string, expiresAt time.Time) error {
	const query = "INSERT INTO sessions (token_hash, user_id, expires_at) VALUES ($1, $2, $3)"
	_, err := r.pool.Exec(ctx, query, tokenHash, userID, expiresAt)
	if err != nil {
		return fmt.Errorf("insert session: %w", err)
	}
	return nil
}

func (r *SessionRepository) Refresh(ctx context.Context, tokenHash string, expiresAt time.Time) (string, error) {
	const query = "UPDATE sessions SET expires_at=$1 WHERE token_hash=$2 AND expires_at > now() RETURNING user_id"
	var userID string
	err := r.pool.QueryRow(ctx, query, expiresAt, tokenHash).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", repository.ErrSessionNotFound
	}
	if err != nil {
		return "", fmt.Errorf("Failed to refresh:%w", err)
	}
	return userID, nil
}

func (r *SessionRepository) Delete(ctx context.Context, tokenHash string) error {
	_, err := r.pool.Exec(ctx, "DELETE FROM sessions WHERE token_hash = $1", tokenHash)
	return err
}
