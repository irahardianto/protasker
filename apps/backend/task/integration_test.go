package task

import (
	"context"
	"testing"
	"encore.dev/beta/auth"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Mock auth handler for testing
func withAuth(ctx context.Context, userID string) context.Context {
	return auth.WithContext(ctx, auth.UID(userID), nil)
}

func TestSearchAPI(t *testing.T) {
    // Setup
    ctx := withAuth(context.Background(), "user-api-test")
    
    // Create task directly via service to bypass API overhead for setup
    _, err := svc.Create(ctx, "user-api-test", "Unique Searchable Title", nil)
    require.NoError(t, err)

    // Test Search API
    res, err := Search(ctx, &SearchTasksParams{Query: "Unique"})
    require.NoError(t, err)
    
    assert.NotEmpty(t, res.Tasks)
    assert.Equal(t, "Unique Searchable Title", res.Tasks[0].Title)
    
    // Test No Results
    resEmpty, err := Search(ctx, &SearchTasksParams{Query: "NonExistent"})
    require.NoError(t, err)
    assert.Empty(t, resEmpty.Tasks)
}
