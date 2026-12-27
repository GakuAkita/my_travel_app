package service

import (
	"context"
	"my_travel_backend/internal/model"
)

type AuthService struct {
}

func NewAuthService() *AuthService { return &AuthService{} }

func SignUp(ctx context.Context, email, password string) (*model.User, error) {

}
