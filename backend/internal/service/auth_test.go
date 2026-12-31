package service

import (
	"context"
	"errors"
	"my_travel_backend/internal/model"
	"my_travel_backend/internal/repository/repositorytest"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"
)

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
			repo := &repositorytest.FakeUserRepository{}
			s := NewAuthService(repo, &repositorytest.FakeSessionRepository{})

			user, err := s.SignUp(context.Background(), tt.email, tt.password)

			if !errors.Is(err, tt.want) {
				t.Errorf("err = %v, want %v", err, tt.want)
			}
			if user != nil {
				t.Errorf("user = %+v, want nil", user)
			}
			if repo.Called {
				t.Error("Create was called for invalid input")
			}
		})
	}
}

func TestSignUp_Success(t *testing.T) {
	const password = "password1"
	s := NewAuthService(&repositorytest.FakeUserRepository{}, &repositorytest.FakeSessionRepository{})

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
	s := NewAuthService(&repositorytest.FakeUserRepository{Err: dbErr}, &repositorytest.FakeSessionRepository{})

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
			sessions := &repositorytest.FakeSessionRepository{}
			s := NewAuthService(&repositorytest.FakeUserRepository{User: stored}, sessions)

			before := time.Now()
			user, token, err := s.SignIn(context.Background(), tt.email, tt.password)
			after := time.Now()

			if !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			if tt.want != nil {
				if user != nil {
					t.Errorf("user = %+v, want nil", user)
				}
				if token != "" {
					t.Error("got a token after a failed sign-in")
				}
				if len(sessions.Created) != 0 {
					t.Errorf("sessions = %+v, want none after a failed sign-in", sessions.Created)
				}
				return
			}
			if user == nil || user.ID != stored.ID {
				t.Errorf("user = %+v, want %+v", user, stored)
			}
			if len(sessions.Created) != 1 {
				t.Fatalf("created %d sessions, want 1", len(sessions.Created))
			}
			got := sessions.Created[0]
			if got.UserID != stored.ID {
				t.Errorf("session user = %q, want %q", got.UserID, stored.ID)
			}
			if token == "" || got.TokenHash != hashToken(token) {
				t.Errorf("stored hash %q does not match the returned token", got.TokenHash)
			}
			if got.ExpiresAt.Before(before.Add(SessionDuration)) || got.ExpiresAt.After(after.Add(SessionDuration)) {
				t.Errorf("expiresAt = %v, want %v after sign-in", got.ExpiresAt, SessionDuration)
			}
		})
	}
}

func TestSignIn_UnexpectedError(t *testing.T) {
	const password = "password1"
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	dbErr := errors.New("db down")
	tests := []struct {
		name     string
		repo     *repositorytest.FakeUserRepository
		sessions *repositorytest.FakeSessionRepository
		want     error
	}{
		{"user repository error", &repositorytest.FakeUserRepository{Err: dbErr}, &repositorytest.FakeSessionRepository{}, dbErr},
		{
			"session repository error",
			&repositorytest.FakeUserRepository{User: &model.User{ID: "user-id", Email: "a@example.com", HashedPassword: string(hash)}},
			&repositorytest.FakeSessionRepository{Err: dbErr},
			dbErr,
		},
		{
			"broken stored hash",
			&repositorytest.FakeUserRepository{User: &model.User{Email: "a@example.com", HashedPassword: "broken"}},
			&repositorytest.FakeSessionRepository{},
			bcrypt.ErrHashTooShort,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, err := NewAuthService(tt.repo, tt.sessions).SignIn(context.Background(), "a@example.com", password)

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

func TestMe(t *testing.T) {
	sampleUser := model.User{
		ID:    "Samp",
		Email: "samp@gmail.com",
	}
	token := "hash"
	sessions := &repositorytest.FakeSessionRepository{
		Created: []repositorytest.FakeSession{
			{
				TokenHash: hashToken(token),
				UserID:    sampleUser.ID,
				// Shorter than SessionDuration, so that the refresh is visible.
				ExpiresAt: time.Now().Add(time.Hour),
			},
		},
	}
	s := NewAuthService(&repositorytest.FakeUserRepository{User: &sampleUser}, sessions)

	before := time.Now()
	user, err := s.Me(context.Background(), token)
	after := time.Now()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if user.ID != sampleUser.ID {
		t.Errorf("user ID = %q, want %q", user.ID, sampleUser.ID)
	}
	got := sessions.Created[0].ExpiresAt
	if got.Before(before.Add(SessionDuration)) || got.After(after.Add(SessionDuration)) {
		t.Errorf("expiresAt = %v, want %v after the call", got, SessionDuration)
	}
}

func TestMe_Error(t *testing.T) {
	const token = "token"
	dbErr := errors.New("db down")
	user := &model.User{ID: "user-id"}
	found := &repositorytest.FakeUserRepository{User: user}
	session := func(expiresIn time.Duration) *repositorytest.FakeSessionRepository {
		return &repositorytest.FakeSessionRepository{Created: []repositorytest.FakeSession{
			{TokenHash: hashToken(token), UserID: user.ID, ExpiresAt: time.Now().Add(expiresIn)},
		}}
	}

	tests := []struct {
		name     string
		token    string
		users    *repositorytest.FakeUserRepository
		sessions *repositorytest.FakeSessionRepository
		want     error
		// Only an AppError reaches the client. Any other error becomes a 500,
		// so that a database failure doesn't sign the user out.
		wantAppErr bool
	}{
		{"empty token", "", found, session(time.Hour), ErrUnauthenticated, true},
		{"unknown token", "other", found, session(time.Hour), ErrUnauthenticated, true},
		{"expired session", token, found, session(-time.Hour), ErrUnauthenticated, true},
		{"user no longer exists", token, &repositorytest.FakeUserRepository{}, session(time.Hour), ErrUnauthenticated, true},
		{"session repository error", token, found, &repositorytest.FakeSessionRepository{Err: dbErr}, dbErr, false},
		{"user repository error", token, &repositorytest.FakeUserRepository{Err: dbErr}, session(time.Hour), dbErr, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewAuthService(tt.users, tt.sessions).Me(context.Background(), tt.token)

			if !errors.Is(err, tt.want) {
				t.Errorf("err = %v, want it to wrap %v", err, tt.want)
			}
			var appErr *AppError
			if errors.As(err, &appErr) != tt.wantAppErr {
				t.Errorf("err = %v, want AppError = %v", err, tt.wantAppErr)
			}
			if got != nil {
				t.Errorf("user = %+v, want nil", got)
			}
		})
	}
}

func TestSignOut(t *testing.T) {
	const token = "token"
	dbErr := errors.New("db down")

	tests := []struct {
		name         string
		token        string
		repoErr      error
		want         error
		wantAppErr   bool
		wantSessions []string
	}{
		{"only the given session is removed", token, nil, nil, false, []string{"other-device"}},
		{"unknown token is not an error", "unknown", nil, nil, false, []string{token, "other-device"}},
		{"empty token", "", nil, ErrUnauthenticated, true, []string{token, "other-device"}},
		{"repository error", token, dbErr, dbErr, false, []string{token, "other-device"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			expiresAt := time.Now().Add(time.Hour)
			sessions := &repositorytest.FakeSessionRepository{
				Err: tt.repoErr,
				Created: []repositorytest.FakeSession{
					{TokenHash: hashToken(token), UserID: "user-id", ExpiresAt: expiresAt},
					{TokenHash: hashToken("other-device"), UserID: "user-id", ExpiresAt: expiresAt},
				},
			}

			err := NewAuthService(&repositorytest.FakeUserRepository{}, sessions).SignOut(context.Background(), tt.token)

			if !errors.Is(err, tt.want) {
				t.Errorf("err = %v, want %v", err, tt.want)
			}
			var appErr *AppError
			if errors.As(err, &appErr) != tt.wantAppErr {
				t.Errorf("err = %v, want AppError = %v", err, tt.wantAppErr)
			}
			if len(sessions.Created) != len(tt.wantSessions) {
				t.Fatalf("got %d sessions, want %d", len(sessions.Created), len(tt.wantSessions))
			}
			for i, want := range tt.wantSessions {
				if sessions.Created[i].TokenHash != hashToken(want) {
					t.Errorf("session %d is not the one for %q", i, want)
				}
			}
		})
	}
}
