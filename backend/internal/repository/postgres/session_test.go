package postgres

import (
	"context"
	"errors"
	"my_travel_backend/internal/repository"
	"testing"
	"time"
)

const testTokenHash = "token-hash"

func TestSessionRepository_Create(t *testing.T) {
	resetDB(t)
	ctx := context.Background()
	user := createTestUser(t, NewUserRepository(testPool), testEmail)
	repo := NewSessionRepository(testPool)
	// PostgreSQL stores microseconds, so a more precise time wouldn't compare equal.
	expiresAt := time.Now().Add(time.Hour).Truncate(time.Microsecond)

	if err := repo.Create(ctx, testTokenHash, user.ID, expiresAt); err != nil {
		t.Fatal(err)
	}

	var gotUserID string
	var gotExpiresAt, gotCreatedAt time.Time
	err := testPool.QueryRow(ctx,
		"SELECT user_id, expires_at, created_at FROM sessions WHERE token_hash = $1", testTokenHash,
	).Scan(&gotUserID, &gotExpiresAt, &gotCreatedAt)
	if err != nil {
		t.Fatalf("read session: %v", err)
	}
	if gotUserID != user.ID {
		t.Errorf("user_id = %q, want %q", gotUserID, user.ID)
	}
	if !gotExpiresAt.Equal(expiresAt) {
		t.Errorf("expires_at = %v, want %v", gotExpiresAt, expiresAt)
	}
	if gotCreatedAt.IsZero() {
		t.Error("created_at is not set")
	}
}

func TestSessionRepository_Create_Rejected(t *testing.T) {
	resetDB(t)
	ctx := context.Background()
	user := createTestUser(t, NewUserRepository(testPool), testEmail)
	repo := NewSessionRepository(testPool)
	expiresAt := time.Now().Add(time.Hour)
	if err := repo.Create(ctx, testTokenHash, user.ID, expiresAt); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name      string
		tokenHash string
		userID    string
	}{
		{"duplicate token", testTokenHash, user.ID},
		{"unknown user", "another-hash", "00000000-0000-0000-0000-000000000000"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := repo.Create(ctx, tt.tokenHash, tt.userID, expiresAt); err == nil {
				t.Error("err = nil, want an error")
			}
		})
	}
}

func createTestSession(t *testing.T, repo *SessionRepository, tokenHash, userID string, expiresAt time.Time) {
	t.Helper()
	if err := repo.Create(context.Background(), tokenHash, userID, expiresAt); err != nil {
		t.Fatalf("create session %q: %v", tokenHash, err)
	}
}

func assertExpiresAt(t *testing.T, tokenHash string, want time.Time) {
	t.Helper()
	var got time.Time
	err := testPool.QueryRow(context.Background(),
		"SELECT expires_at FROM sessions WHERE token_hash = $1", tokenHash,
	).Scan(&got)
	if err != nil {
		t.Fatalf("read session %q: %v", tokenHash, err)
	}
	if !got.Equal(want) {
		t.Errorf("session %q expires_at = %v, want %v", tokenHash, got, want)
	}
}

func TestSessionRepository_Refresh(t *testing.T) {
	resetDB(t)
	userRepo := NewUserRepository(testPool)
	user := createTestUser(t, userRepo, testEmail)
	other := createTestUser(t, userRepo, "b@example.com")
	repo := NewSessionRepository(testPool)
	now := time.Now().Truncate(time.Microsecond)
	oldExpiry, newExpiry := now.Add(time.Hour), now.Add(48*time.Hour)
	createTestSession(t, repo, testTokenHash, user.ID, oldExpiry)
	createTestSession(t, repo, "other-hash", other.ID, oldExpiry)

	userID, err := repo.Refresh(context.Background(), testTokenHash, newExpiry)

	if err != nil {
		t.Fatal(err)
	}
	if userID != user.ID {
		t.Errorf("userID = %q, want %q", userID, user.ID)
	}
	assertExpiresAt(t, testTokenHash, newExpiry)
	assertExpiresAt(t, "other-hash", oldExpiry)
}

func TestSessionRepository_Refresh_NotFound(t *testing.T) {
	resetDB(t)
	user := createTestUser(t, NewUserRepository(testPool), testEmail)
	repo := NewSessionRepository(testPool)
	now := time.Now().Truncate(time.Microsecond)
	expired := now.Add(-time.Minute)
	createTestSession(t, repo, "expired-hash", user.ID, expired)

	tests := []struct {
		name      string
		tokenHash string
	}{
		{"unknown token", "unknown-hash"},
		{"expired session", "expired-hash"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userID, err := repo.Refresh(context.Background(), tt.tokenHash, now.Add(time.Hour))

			if !errors.Is(err, repository.ErrSessionNotFound) {
				t.Errorf("err = %v, want %v", err, repository.ErrSessionNotFound)
			}
			if userID != "" {
				t.Errorf("userID = %q, want empty", userID)
			}
		})
	}
	assertExpiresAt(t, "expired-hash", expired)
}

func TestSessionRepository_Delete(t *testing.T) {
	resetDB(t)
	ctx := context.Background()
	user := createTestUser(t, NewUserRepository(testPool), testEmail)
	repo := NewSessionRepository(testPool)
	expiresAt := time.Now().Add(time.Hour).Truncate(time.Microsecond)
	createTestSession(t, repo, testTokenHash, user.ID, expiresAt)
	// The same user signed in on another device, which must stay signed in.
	createTestSession(t, repo, "other-device-hash", user.ID, expiresAt)

	if err := repo.Delete(ctx, testTokenHash); err != nil {
		t.Fatal(err)
	}

	if _, err := repo.Refresh(ctx, testTokenHash, expiresAt); !errors.Is(err, repository.ErrSessionNotFound) {
		t.Errorf("Refresh after Delete: err = %v, want %v", err, repository.ErrSessionNotFound)
	}
	assertExpiresAt(t, "other-device-hash", expiresAt)

	// Deleting a session that doesn't exist is not an error.
	if err := repo.Delete(ctx, testTokenHash); err != nil {
		t.Errorf("second Delete: err = %v, want nil", err)
	}
}
