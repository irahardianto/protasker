package postgres

import (
	"context"

	"encore.app/user/domain"
	"encore.dev/storage/sqldb"
)

type Repository struct {
	db *sqldb.Database
}

func New(db *sqldb.Database) *Repository { return &Repository{db: db} }

func (r *Repository) Save(ctx context.Context, u *domain.User) error {
	_, err := r.db.Exec(ctx, "INSERT INTO users (id, email, password_hash, display_name) VALUES ($1, $2, $3, $4)",
		u.ID, u.Email, u.PasswordHash, u.DisplayName)
	return err
}

func (r *Repository) Update(ctx context.Context, u *domain.User) error {
	_, err := r.db.Exec(ctx, "UPDATE users SET display_name = $1 WHERE email = $2",
		u.DisplayName, u.Email)
	return err
}

func (r *Repository) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	u := &domain.User{}
	err := r.db.QueryRow(ctx, "SELECT id, email, password_hash, display_name FROM users WHERE email = $1", email).
		Scan(&u.ID, &u.Email, &u.PasswordHash, &u.DisplayName)
	return u, err
}
