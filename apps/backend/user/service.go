package user

import (
	"context"
	"time"

	"encore.app/user/adapters/postgres"
	"encore.app/user/domain"
	"golang.org/x/crypto/bcrypt"
)

// Service wiring
var (
	repo        = postgres.New(DB)
	authService = &AuthService{Repo: repo}
)

type AuthService struct {
	Repo domain.UserRepository
}

func (s *AuthService) Register(ctx context.Context, email, password, name string) error {
	hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	u, err := domain.NewUser(email, string(hash), name)
	if err != nil {
		return err
	}
	// Simple ID generation for MVP
	u.ID = email + "-" + time.Now().String()
	return s.Repo.Save(ctx, u)
}

func (s *AuthService) Login(ctx context.Context, email, password string) (string, error) {
	u, err := s.Repo.FindByEmail(ctx, email)
	if err != nil {
		return "", err
	}
	err = bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password))
	if err != nil {
		return "", err
	}
	return "dummy-token", nil
}

func (s *AuthService) UpdateUser(ctx context.Context, email, name string) error {
	u, err := s.Repo.FindByEmail(ctx, email)
	if err != nil {
		return err
	}
	u.DisplayName = name
	return s.Repo.Update(ctx, u)
}
