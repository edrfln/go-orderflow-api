// Package service holds business logic.
package service

import (
	"context"
	"strings"
	"time"

	"github.com/rosa/go-orderflow-api/internal/auth"
	"github.com/rosa/go-orderflow-api/internal/domain"
	"github.com/rosa/go-orderflow-api/internal/repository"
)

// AuthService handles registration, login and profile lookup.
type AuthService struct {
	users  repository.UserRepository
	tokens *auth.TokenManager
}

// NewAuthService creates an AuthService.
func NewAuthService(users repository.UserRepository, tokens *auth.TokenManager) *AuthService {
	return &AuthService{users: users, tokens: tokens}
}

// Register creates a customer account.
func (s *AuthService) Register(ctx context.Context, email, password, name string) (*domain.User, error) {
	hash, err := auth.HashPassword(password)
	if err != nil {
		return nil, err
	}
	u := &domain.User{
		Email: strings.ToLower(strings.TrimSpace(email)), PasswordHash: hash,
		Name: strings.TrimSpace(name), Role: domain.RoleCustomer,
	}
	if err := s.users.Create(ctx, u); err != nil {
		return nil, err
	}
	return u, nil
}

// Login verifies credentials and returns an access token.
func (s *AuthService) Login(ctx context.Context, email, password string) (string, time.Duration, error) {
	u, err := s.users.GetByEmail(ctx, strings.ToLower(strings.TrimSpace(email)))
	if err != nil {
		if err == domain.ErrNotFound {
			return "", 0, domain.ErrInvalidCredentials
		}
		return "", 0, err
	}
	if !auth.CheckPassword(u.PasswordHash, password) {
		return "", 0, domain.ErrInvalidCredentials
	}
	return s.tokens.Generate(u.ID, u.Role)
}

// GetProfile returns the user with the given id.
func (s *AuthService) GetProfile(ctx context.Context, id int64) (*domain.User, error) {
	return s.users.GetByID(ctx, id)
}
