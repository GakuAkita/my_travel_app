package postgres

import (
	"context"
	"fmt"
	"time"
)

type SessionRepository struct{}

func NewSessionRepository() *SessionRepository {
	return &SessionRepository{}
}

func (r *SessionRepository) Create(ctx context.Context, tokenHash string, userID string, expiresAt time.Time) error {
	return fmt.Errorf("Not implemented")
}

func (r *SessionRepository) Refresh(ctx context.Context, tokenHash string, expiresAt time.Time) (string, error) {
	return "aa", nil
}

func (r *SessionRepository) Delete(ctx context.Context, tokenHash string) error {
	return fmt.Errorf("Not implemented")
}
