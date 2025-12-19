package service

import (
	"context"
	"encore.app/list/domain"
)

type Service struct {
	repo domain.Repository
}

func New(repo domain.Repository) *Service {
    return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, userID, title string) (*domain.List, error) {
    l, err := domain.NewList(userID, title)
    if err != nil {
        return nil, err
    }
    if err := s.repo.Save(ctx, l); err != nil {
        return nil, err
    }
	return l, nil
}

func (s *Service) List(ctx context.Context, userID string) ([]*domain.List, error) {
	return s.repo.List(ctx, userID)
}

func (s *Service) Delete(ctx context.Context, id string) error {
    return s.repo.Delete(ctx, id)
}
