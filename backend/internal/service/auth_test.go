package service

import (
	"context"
	"my_travel_backend/internal/model"
	"my_travel_backend/internal/repository"
	"testing"
)

type FakeUserRepository struct{}

func (r *FakeUserRepository) Create(ctx context.Context, email string, hashedPassword string) (*model.User, error) {
	return &model.User{
		ID:    "user-id",
		Email: "test@gmail.com",
	}, nil
}

func newFakeUserRepository() repository.UserRepository {
	return &FakeUserRepository{}
}

func newTestAuthService() *AuthService {
	repo := newFakeUserRepository()
	s := NewAuthService(repo)
	return s
}

func TestSignUp_InvalidInput(t *testing.T) {
	s := newTestAuthService()

}
