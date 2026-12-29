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
		return nil, fmt.Errorf("create user: %w", err)
	}
	return user, nil
}

// SignIn returns ErrInvalidCredentials for both an unknown email and a wrong
// password, so the response doesn't reveal which one was wrong.
func (s *AuthService) SignIn(ctx context.Context, email, password string) (*model.User, error) {
	email = normalizeEmail(email)

	user, err := s.userRepo.FindByEmail(ctx, email)
	if errors.Is(err, repository.ErrUserNotFound) {
		return nil, ErrInvalidCredentials
	}
	if err != nil {
		return nil, fmt.Errorf("find user: %w", err)
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.HashedPassword), []byte(password))
	if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
		return nil, ErrInvalidCredentials
	}
	if err != nil {
		return nil, fmt.Errorf("compare password: %w", err)
	}

	// when signed-in, new session is created. Refresh is done in Me.
	token := newSessionToken()
	hashToken := hashToken(token)
	err = s.sessionRepo.Create(ctx, hashToken, user.ID, time.Now())
	if err != nil {
		return nil, fmt.Errorf("Session Create: %w", err)
	}
	return user, nil
}

// normalizeEmail must be used by both SignUp and SignIn, so that a stored email
// is always found again.
func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func newSessionToken() string {
	return rand.Text()
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
