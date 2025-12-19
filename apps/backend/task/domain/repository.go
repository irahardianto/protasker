package domain

import "context"

type TaskRepository interface {
	Save(ctx context.Context, t *Task) error
	List(ctx context.Context, userID string) ([]*Task, error)
	FindByID(ctx context.Context, id string) (*Task, error)
	Search(ctx context.Context, userID string, query string) ([]*Task, error)
	Update(ctx context.Context, t *Task) error
	Delete(ctx context.Context, id string) error
}
