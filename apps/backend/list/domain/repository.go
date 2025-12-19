package domain

import "context"

type Repository interface {
	Save(ctx context.Context, list *List) error
	List(ctx context.Context, userID string) ([]*List, error)
	Delete(ctx context.Context, id string) error
}
