package service

import (
	"context"
	"errors"
	"my_travel_backend/internal/model"
	"my_travel_backend/internal/repository"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

// fakeUserRepository creates the user it is given and finds only user.
// If err is set, every method returns it.
type fakeUserRepository struct {
	user   *model.User
	err    error
	called bool
}

func (r *fakeUserRepository) Create(ctx context.Context, email string, hashedPassword string) (*model.User, error) {
	r.called = true
	if r.err != nil {
		return nil, r.err
	}
	return &model.User{
		ID:             "user-id",
		Email:          email,
		HashedPassword: hashedPassword,
	}, nil
}

func (r *fakeUserRepository) FindByEmail(ctx context.Context, email string) (*model.User, error) {
	if r.err != nil {
		return nil, r.err
	}
	if r.user == nil || r.user.Email != email {
		return nil, repository.ErrUserNotFound
	}
	return r.user, nil
}

func TestSignUp_InvalidInput(t *testing.T) {
	tests := []struct {
		name     string
		email    string
		password string
		want     error
	}{
		{"empty email", "", "password1", ErrInvalidEmail},
		{"blank email", "   ", "password1", ErrInvalidEmail},
		{"bad email format", "nope", "password1", ErrInvalidEmail},
		{"email with display name", "Bob <bob@example.com>", "password1", ErrInvalidEmail},
		{"too long email", strings.Repeat("a", maxEmailLen+1), "password1", ErrTooLongEmail},
		{"empty password", "a@example.com", "", ErrInvalidPassword},
		{"too short password", "a@example.com", strings.Repeat("a", minPasswordLen-1), ErrInvalidPassword},
		{"too long password", "a@example.com", strings.Repeat("a", maxPasswordLen+1), ErrInvalidPassword},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeUserRepository{}
			s := NewAuthService(repo)

			user, err := s.SignUp(context.Background(), tt.email, tt.password)

			if !errors.Is(err, tt.want) {
				t.Errorf("err = %v, want %v", err, tt.want)
			}
			if user != nil {
				t.Errorf("user = %+v, want nil", user)
			}
			if repo.called {
				t.Error("Create was called for invalid input")
			}
		})
	}
}

func TestSignUp_Success(t *testing.T) {
	const password = "password1"
	s := NewAuthService(&fakeUserRepository{})

	user, err := s.SignUp(context.Background(), " A@Example.com ", password)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if want := "a@example.com"; user.Email != want {
		t.Errorf("email = %q, want %q", user.Email, want)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.HashedPassword), []byte(password)); err != nil {
		t.Errorf("stored hash does not match the password: %v", err)
	}
}

func TestSignUp_RepositoryError(t *testing.T) {
	dbErr := errors.New("db down")
	s := NewAuthService(&fakeUserRepository{err: dbErr})

	user, err := s.SignUp(context.Background(), "a@example.com", "password1")

	if !errors.Is(err, dbErr) {
		t.Errorf("err = %v, want it to wrap %v", err, dbErr)
	}
	// An unexpected error must not be an AppError, or its message would reach the client.
	var appErr *AppError
	if errors.As(err, &appErr) {
		t.Errorf("err = %v, want a non-AppError", err)
	}
	if user != nil {
		t.Errorf("user = %+v, want nil", user)
	}
}

func TestSignIn(t *testing.T) {
	const password = "password1"
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	stored := &model.User{ID: "user-id", Email: "a@example.com", HashedPassword: string(hash)}

	tests := []struct {
		name     string
		email    string
		password string
		want     error
	}{
		{"correct", "a@example.com", password, nil},
		{"email is normalized", " A@Example.com ", password, nil},
		{"unknown email", "b@example.com", password, ErrInvalidCredentials},
		{"wrong password", "a@example.com", "password2", ErrInvalidCredentials},
		{"empty email", "", password, ErrInvalidCredentials},
		{"empty password", "a@example.com", "", ErrInvalidCredentials},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewAuthService(&fakeUserRepository{user: stored})

			user, err := s.SignIn(context.Background(), tt.email, tt.password)

			if !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			if tt.want != nil {
				if user != nil {
					t.Errorf("user = %+v, want nil", user)
				}
				return
			}
			if user == nil || user.ID != stored.ID {
				t.Errorf("user = %+v, want %+v", user, stored)
			}
		})
	}
}

func TestSignIn_UnexpectedError(t *testing.T) {
	dbErr := errors.New("db down")
	tests := []struct {
		name string
		repo *fakeUserRepository
		want error
	}{
		{"repository error", &fakeUserRepository{err: dbErr}, dbErr},
		{
			"broken stored hash",
			&fakeUserRepository{user: &model.User{Email: "a@example.com", HashedPassword: "broken"}},
			bcrypt.ErrHashTooShort,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewAuthService(tt.repo).SignIn(context.Background(), "a@example.com", "password1")

			if !errors.Is(err, tt.want) {
				t.Errorf("err = %v, want it to wrap %v", err, tt.want)
			}
			var appErr *AppError
			if errors.As(err, &appErr) {
				t.Errorf("err = %v, want a non-AppError", err)
			}
		})
	}
}
