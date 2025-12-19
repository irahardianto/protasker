package postgres_test

import (
	"context"
	"testing"

	"encore.app/user"
	"encore.app/user/adapters/postgres"
	"encore.app/user/domain"
	"github.com/stretchr/testify/assert"
)

func TestSave(t *testing.T) {
	repo := postgres.New(user.DB)
	u, _ := domain.NewUser("save@test.com", "hash", "Saver")
	u.ID = "test-id"

	err := repo.Save(context.Background(), u)
	assert.NoError(t, err)

	found, err := repo.FindByEmail(context.Background(), "save@test.com")
	assert.NoError(t, err)
	assert.Equal(t, "Saver", found.DisplayName)
}
