package repositorytest

import (
	"context"
	"errors"
	"my_travel_backend/internal/model"
	"my_travel_backend/internal/repository"
	"time"
)

// FakeUserRepository creates the user it is given and finds only user.
// If err is set, every method returns it.
type FakeUserRepository struct {
	User   *model.User
	Err    error
	Called bool
}

func (r *FakeUserRepository) Create(ctx context.Context, email string, hashedPassword string) (*model.User, error) {
	r.Called = true
	if r.Err != nil {
		return nil, r.Err
	}
	return &model.User{
		ID:             "user-id",
		Email:          email,
		HashedPassword: hashedPassword,
	}, nil
}

func (r *FakeUserRepository) FindByEmail(ctx context.Context, email string) (*model.User, error) {
	if r.Err != nil {
		return nil, r.Err
	}
	if r.User == nil || r.User.Email != email {
		return nil, repository.ErrUserNotFound
	}
	return r.User, nil
}

func (r *FakeUserRepository) FindById(ctx context.Context, id string) (*model.User, error) {
	if r.User.ID == id {
		return r.User, nil
	} else {
		return nil, repository.ErrUserNotFound
	}
}

// FakeSessionRepository records the sessions it is asked to create.
// If err is set, every method returns it.
type FakeSessionRepository struct {
	Err     error
	Created []FakeSession
}

type FakeSession struct {
	TokenHash string
	UserID    string
	ExpiresAt time.Time
}

func (r *FakeSessionRepository) Create(ctx context.Context, tokenHash string, userID string, expiresAt time.Time) error {
	if r.Err != nil {
		return r.Err
	}
	r.Created = append(r.Created, FakeSession{TokenHash: tokenHash, UserID: userID, ExpiresAt: expiresAt})
	return nil
}

func (r *FakeSessionRepository) Refresh(ctx context.Context, tokenHash string, expiresAt time.Time) (string, error) {
	if r.Err != nil {
		return "", r.Err
	}
	for _, session := range r.Created {
		if session.TokenHash == tokenHash {
			if session.UserID != "" {
				return session.UserID, r.Err
			} else {
				return "", errors.New("This is FakeSessionRepository error. The user id in Created should not be empty!")
			}
		}
	}

	return "", repository.ErrUserNotFound
}

func (r *FakeSessionRepository) Delete(ctx context.Context, tokenHash string) error {
	// Check if the tokenHash exists in Created.
	return r.Err
}
