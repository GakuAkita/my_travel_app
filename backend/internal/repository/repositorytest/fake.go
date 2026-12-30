package repositorytest

import (
	"context"
	"my_travel_backend/internal/model"
	"my_travel_backend/internal/repository"
	"slices"
	"time"
)

// FakeUserRepository creates the user it is given and finds only User.
// If Err is set, every method returns it.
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
	if r.Err != nil {
		return nil, r.Err
	}
	if r.User == nil || r.User.ID != id {
		return nil, repository.ErrUserNotFound
	}
	return r.User, nil
}

// FakeSessionRepository records the sessions it is asked to create.
// If Err is set, every method returns it.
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
	for i := range r.Created {
		session := &r.Created[i]
		if session.TokenHash == tokenHash && session.ExpiresAt.After(time.Now()) {
			session.ExpiresAt = expiresAt
			return session.UserID, nil
		}
	}
	return "", repository.ErrSessionNotFound
}

// Delete removes the session. Deleting a session that doesn't exist is not an error.
func (r *FakeSessionRepository) Delete(ctx context.Context, tokenHash string) error {
	if r.Err != nil {
		return r.Err
	}

	var index int = -1
	for i := range r.Created {
		session := &r.Created[i]
		if session.TokenHash == tokenHash {
			index = i
			break
		}
	}

	if index != -1 {
		r.Created = slices.Delete(r.Created, index, index+1)
	}
	return nil
}
