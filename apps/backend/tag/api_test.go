package tag_test

import (
	"context"
	"testing"

	"encore.app/tag"
	"encore.dev/beta/auth"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateTag(t *testing.T) {
	uid := "test-user-tag-1"
	ctx := auth.WithContext(context.Background(), auth.UID(uid), nil)

	params := &tag.CreateTagParams{
		Name: "Urgent",
        Color: "red",
	}

	resp, err := tag.Create(ctx, params)
	require.NoError(t, err)
	assert.Equal(t, "Urgent", resp.Name)
    assert.Equal(t, "red", resp.Color)
	assert.NotEmpty(t, resp.ID)
}
