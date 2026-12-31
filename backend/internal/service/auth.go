package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"my_travel_backend/internal/model"
	"my_travel_backend/internal/repository"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

const (
	maxEmailLen    = 254
	minPasswordLen = 8
	maxPasswordLen = 72 // bcrypt accepts at most 72 bytes
)

// SessionDuration is how long a session lasts after sign-in.
const SessionDuration = 30 * 24 * time.Hour

type AuthService struct {
	userRepo    repository.IUserRepository
	sessionRepo repository.ISessionRepository
}

func NewAuthService(userRepo repository.IUserRepository, sessionRepo repository.ISessionRepository) *AuthService {
	return &AuthService{userRepo: userRepo, sessionRepo: sessionRepo}
}

func (s *AuthService) SignUp(ctx context.Context, email, password string) (*model.User, error) {
	email = normalizeEmail(email)
	if len(email) > maxEmailLen {
		return nil, ErrTooLongEmail
	}
	if !validateEmail(email) {
		return nil, ErrInvalidEmail
	}
	if len(password) < minPasswordLen || len(password) > maxPasswordLen {
		return nil, ErrInvalidPassword
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	user, err := s.userRepo.Create(ctx, email, string(hash))
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, fmt.Errorf("Found no user: %w", err)
		} else {
			return nil, fmt.Errorf("create user: %w", err)
		}
	}
	return user, nil
}

// SignIn creates a session and returns the user with the session token. Only the
// token's hash is stored, so the token can't be recovered later.
// It returns ErrInvalidCredentials for both an unknown email and a wrong
// password, so the response doesn't reveal which one was wrong.
func (s *AuthService) SignIn(ctx context.Context, email, password string) (*model.User, string, error) {
	email = normalizeEmail(email)

	user, err := s.userRepo.FindByEmail(ctx, email)
	if errors.Is(err, repository.ErrUserNotFound) {
		return nil, "", ErrInvalidCredentials
	}
	if err != nil {
		return nil, "", fmt.Errorf("find user: %w", err)
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.HashedPassword), []byte(password))
	if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
		return nil, "", ErrInvalidCredentials
	}
	if err != nil {
		return nil, "", fmt.Errorf("compare password: %w", err)
	}

	// when signed-in, new session is created. Refresh is done in Me.
	token := newSessionToken()
	err = s.sessionRepo.Create(ctx, hashToken(token), user.ID, time.Now().Add(SessionDuration))
	if err != nil {
		return nil, "", fmt.Errorf("create session: %w", err)
	}
	return user, token, nil
}

func (s *AuthService) Me(ctx context.Context, token string) (*model.User, error) {
	hashedToken, err := hashTokenWithCheck(token)
	if err != nil {
		return nil, err
	}
	userID, err := s.sessionRepo.Refresh(ctx, hashedToken, time.Now().Add(SessionDuration))
	if errors.Is(err, repository.ErrSessionNotFound) {
		return nil, fmt.Errorf("session not found: %w", ErrUnauthenticated)
	} else if err != nil {
		return nil, fmt.Errorf("Get user from session: %w", err)
	}
	user, err := s.userRepo.FindById(ctx, userID)
	if errors.Is(err, repository.ErrUserNotFound) {
		return nil, fmt.Errorf("Found session, but no user: %w", ErrUnauthenticated)
	} else if err != nil {
		return nil, fmt.Errorf("Find user: %w", err)
	}
	return user, nil
}

func (s *AuthService) SignOut(ctx context.Context, token string) error {
	hashedToken, err := hashTokenWithCheck(token)
	if err != nil {
		return err
	}
	err = s.sessionRepo.Delete(ctx, hashedToken)
	if err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}

// normalizeEmail must be used by both SignUp and SignIn, so that a stored email
// is always found again.
func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func newSessionToken() string {
	return rand.Text()
}

func hashTokenWithCheck(token string) (string, error) {
	if token == "" {
		return "", fmt.Errorf("empty tokne:%w", ErrUnauthenticated)
	}
	return hashToken(token), nil
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
