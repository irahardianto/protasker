package task

import (
	"context"
    "time"
	"encore.app/task/adapters/postgres"
	"encore.app/task/domain"
)

var (
	repo = postgres.New(DB)
	svc  = &Service{repo: repo}
)

type Service struct {
	repo domain.TaskRepository
}

func (s *Service) Create(ctx context.Context, userID, title string, listID *string) (*domain.Task, error) {
	t, err := domain.NewTask(userID, title, listID)
	if err != nil {
		return nil, err
	}
	if err := s.repo.Save(ctx, t); err != nil {
		return nil, err
	}
	return t, nil
}

func (s *Service) List(ctx context.Context, userID string) ([]*domain.Task, error) {

	return s.repo.List(ctx, userID)

}

func (s *Service) Search(ctx context.Context, userID string, query string) ([]*domain.Task, error) {
	return s.repo.Search(ctx, userID, query)
}



func (s *Service) Update(ctx context.Context, userID string, id string, params *UpdateTaskParams) error {
	existing, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if existing.UserID != userID {
		return domain.ErrTaskNotFound
	}

	if params.Title != nil {
		existing.Title = *params.Title
	}
	if params.Description != nil {
		existing.Description = *params.Description
	}
	if params.Status != nil {
		existing.Status = domain.TaskStatus(*params.Status)
	}
	if params.Priority != nil {
		existing.Priority = *params.Priority
	}
	if params.DueDate != nil {
		existing.DueDate = params.DueDate // Ptr assignment is fine
	}
	if params.TagIDs != nil {
		existing.TagIDs = params.TagIDs
	}
	
	existing.UpdatedAt = time.Now()

	return s.repo.Update(ctx, existing)
}
