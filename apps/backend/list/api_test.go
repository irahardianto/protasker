package list_test

import (
	"context"
	"testing"

	"encore.app/list"
	"encore.dev/beta/auth"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateList(t *testing.T) {
	uid := "test-user-1"
	ctx := auth.WithContext(context.Background(), auth.UID(uid), nil)

	params := &list.CreateListParams{
		Title: "Test List",
	}

	resp, err := list.Create(ctx, params)
	require.NoError(t, err)
	assert.Equal(t, "Test List", resp.Title)
	assert.NotEmpty(t, resp.ID)
}

func TestListLists(t *testing.T) {
    uid := "test-user-2"
	ctx := auth.WithContext(context.Background(), auth.UID(uid), nil)

	_, err := list.Create(ctx, &list.CreateListParams{Title: "List A"})
    require.NoError(t, err)
    _, err = list.Create(ctx, &list.CreateListParams{Title: "List B"})
    require.NoError(t, err)
    
    resp, err := list.List(ctx)
    require.NoError(t, err)
    assert.Len(t, resp.Lists, 2)
}
