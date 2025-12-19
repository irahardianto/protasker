package postgres_test

import (
	"context"
	"testing"
    "time"

	"encore.app/task/adapters/postgres"
	"encore.app/task/domain"
    "encore.dev/storage/sqldb"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
    "github.com/google/uuid"
)

var testDB = sqldb.Named("tasks")

func TestSaveWithListIDAndTags(t *testing.T) {
    repo := postgres.New(testDB)
    ctx := context.Background()
    
    listID := "list-123"
    tagID := "tag-abc"
    
    task := &domain.Task{
        ID: uuid.NewString(),
        UserID: "user-1",
        Title: "Task with List",
        Status: domain.StatusTodo,
        CreatedAt: time.Now(),
        UpdatedAt: time.Now(),
        ListID: &listID,
        TagIDs: []string{tagID},
    }
    
    err := repo.Save(ctx, task)
    require.NoError(t, err)
    
    fetched, err := repo.FindByID(ctx, task.ID)
    require.NoError(t, err)
    
    assert.NotNil(t, fetched.ListID)
    if fetched.ListID != nil {
        assert.Equal(t, listID, *fetched.ListID)
    }
    assert.Contains(t, fetched.TagIDs, tagID)
}

func TestSearch(t *testing.T) {
    repo := postgres.New(testDB)
    ctx := context.Background()

    task := &domain.Task{
        ID: uuid.NewString(),
        UserID: "user-search",
        Title: "Searchable Task",
        Status: domain.StatusTodo,
        CreatedAt: time.Now(),
        UpdatedAt: time.Now(),
    }

    err := repo.Save(ctx, task)
    require.NoError(t, err)

    // Verify Search
    results, err := repo.Search(ctx, task.UserID, "Searchable")
    require.NoError(t, err)
    
    assert.NotEmpty(t, results)
    assert.Equal(t, task.ID, results[0].ID)
}
