package postgres

import (
	"context"
	"encore.dev/storage/sqldb"
	"encore.app/list/domain"
)

type Repository struct {
	db *sqldb.Database
}

func New(db *sqldb.Database) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Save(ctx context.Context, list *domain.List) error {
	query := `
        INSERT INTO lists (id, user_id, title, color, created_at)
        VALUES ($1, $2, $3, $4, $5)
    `
    _, err := r.db.Exec(ctx, query, list.ID, list.UserID, list.Title, list.Color, list.CreatedAt)
    return err
}

func (r *Repository) List(ctx context.Context, userID string) ([]*domain.List, error) {
    query := `
        SELECT id, user_id, title, color, created_at
        FROM lists
        WHERE user_id = $1
        ORDER BY created_at ASC
    `
    rows, err := r.db.Query(ctx, query, userID)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    var lists []*domain.List
    for rows.Next() {
        var l domain.List
        if err := rows.Scan(&l.ID, &l.UserID, &l.Title, &l.Color, &l.CreatedAt); err != nil {
            return nil, err
        }
        lists = append(lists, &l)
    }
    return lists, nil
}

func (r *Repository) Delete(ctx context.Context, id string) error {
    query := `DELETE FROM lists WHERE id = $1`
    _, err := r.db.Exec(ctx, query, id)
    return err
}
