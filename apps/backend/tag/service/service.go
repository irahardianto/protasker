package service

import (
	"context"
	"encore.app/tag/domain"
)

type Service struct {
	repo domain.Repository
}

func New(repo domain.Repository) *Service {
    return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, userID, name, color string) (*domain.Tag, error) {
    t, err := domain.NewTag(userID, name, color)
    if err != nil {
        return nil, err
    }
    if err := s.repo.Save(ctx, t); err != nil {
        return nil, err
    }
	return t, nil
}

func (s *Service) List(ctx context.Context, userID string) ([]*domain.Tag, error) {
	return s.repo.List(ctx, userID)
}

func (s *Service) Delete(ctx context.Context, id string) error {
    return s.repo.Delete(ctx, id)
}
