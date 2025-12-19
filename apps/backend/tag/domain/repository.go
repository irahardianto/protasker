package domain

import "context"

type Repository interface {
	Save(ctx context.Context, tag *Tag) error
	List(ctx context.Context, userID string) ([]*Tag, error)
	Delete(ctx context.Context, id string) error
}
