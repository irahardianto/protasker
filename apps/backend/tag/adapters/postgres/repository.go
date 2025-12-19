package postgres

import (
	"context"
	"encore.dev/storage/sqldb"
	"encore.app/tag/domain"
)

type Repository struct {
	db *sqldb.Database
}

func New(db *sqldb.Database) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Save(ctx context.Context, tag *domain.Tag) error {
    query := `
        INSERT INTO tags (id, user_id, name, color, created_at)
        VALUES ($1, $2, $3, $4, $5)
    `
    _, err := r.db.Exec(ctx, query, tag.ID, tag.UserID, tag.Name, tag.Color, tag.CreatedAt)
    return err
}

func (r *Repository) List(ctx context.Context, userID string) ([]*domain.Tag, error) {
    query := `
        SELECT id, user_id, name, color, created_at
        FROM tags
        WHERE user_id = $1
        ORDER BY name ASC
    `
    rows, err := r.db.Query(ctx, query, userID)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    var tags []*domain.Tag
    for rows.Next() {
        var t domain.Tag
        if err := rows.Scan(&t.ID, &t.UserID, &t.Name, &t.Color, &t.CreatedAt); err != nil {
            return nil, err
        }
        tags = append(tags, &t)
    }
    return tags, nil
}

func (r *Repository) Delete(ctx context.Context, id string) error {
    query := `DELETE FROM tags WHERE id = $1`
    _, err := r.db.Exec(ctx, query, id)
    return err
}
