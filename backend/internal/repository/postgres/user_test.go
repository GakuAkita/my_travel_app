package postgres

import (
	"context"
	"errors"
	"my_travel_backend/internal/model"
	"my_travel_backend/internal/repository"
	"testing"
)

const (
	testEmail = "a@example.com"
	testHash  = "hashed-password"
)

func createTestUser(t *testing.T, repo *UserRepository, email string) *model.User {
	t.Helper()
	user, err := repo.Create(context.Background(), email, testHash)
	if err != nil {
		t.Fatalf("create user %q: %v", email, err)
	}
	return user
}

func assertSameUser(t *testing.T, got, want *model.User) {
	t.Helper()
	if got.ID != want.ID || got.Email != want.Email || got.HashedPassword != want.HashedPassword ||
		got.Name != want.Name || !got.CreatedAt.Equal(want.CreatedAt) || !got.LastLogin.Equal(want.LastLogin) {
		t.Errorf("user = %+v, want %+v", got, want)
	}
}

func TestUserRepository_Create(t *testing.T) {
	resetDB(t)
	repo := NewUserRepository(testPool)

	user := createTestUser(t, repo, testEmail)

	if user.ID == "" {
		t.Error("ID is empty")
	}
	if user.Email != testEmail {
		t.Errorf("Email = %q, want %q", user.Email, testEmail)
	}
	if user.HashedPassword != testHash {
		t.Errorf("HashedPassword = %q, want %q", user.HashedPassword, testHash)
	}
	if user.Name != "" {
		t.Errorf("Name = %q, want empty", user.Name)
	}
	if user.CreatedAt.IsZero() {
		t.Error("CreatedAt is not set")
	}
	if user.LastLogin.IsZero() {
		t.Error("LastLogin is not set")
	}
}

func TestUserRepository_Create_DuplicateEmail(t *testing.T) {
	resetDB(t)
	repo := NewUserRepository(testPool)
	createTestUser(t, repo, testEmail)

	user, err := repo.Create(context.Background(), testEmail, "another-hash")

	if !errors.Is(err, repository.ErrEmailTaken) {
		t.Errorf("err = %v, want %v", err, repository.ErrEmailTaken)
	}
	if user != nil {
		t.Errorf("user = %+v, want nil", user)
	}
}

func TestUserRepository_Find(t *testing.T) {
	resetDB(t)
	repo := NewUserRepository(testPool)
	want := createTestUser(t, repo, testEmail)
	// A second user proves that the WHERE clause picks the right row.
	createTestUser(t, repo, "b@example.com")

	t.Run("by email", func(t *testing.T) {
		got, err := repo.FindByEmail(context.Background(), want.Email)
		if err != nil {
			t.Fatal(err)
		}
		assertSameUser(t, got, want)
	})

	t.Run("by id", func(t *testing.T) {
		got, err := repo.FindById(context.Background(), want.ID)
		if err != nil {
			t.Fatal(err)
		}
		assertSameUser(t, got, want)
	})
}

func TestUserRepository_Find_NotFound(t *testing.T) {
	resetDB(t)
	repo := NewUserRepository(testPool)
	createTestUser(t, repo, testEmail)

	tests := []struct {
		name string
		find func() (*model.User, error)
	}{
		{"unknown email", func() (*model.User, error) {
			return repo.FindByEmail(context.Background(), "nobody@example.com")
		}},
		{"unknown id", func() (*model.User, error) {
			return repo.FindById(context.Background(), "00000000-0000-0000-0000-000000000000")
		}},
		{"SQL in email", func() (*model.User, error) {
			return repo.FindByEmail(context.Background(), "' OR '1'='1")
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user, err := tt.find()

			if !errors.Is(err, repository.ErrUserNotFound) {
				t.Errorf("err = %v, want %v", err, repository.ErrUserNotFound)
			}
			if user != nil {
				t.Errorf("user = %+v, want nil", user)
			}
		})
	}
}
