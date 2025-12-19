package task_test

import (
	"context"
	"testing"
	"encore.app/task"
	"github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
    "encore.dev/beta/auth"
)

func TestCreate(t *testing.T) {
    // Mock Auth
    uid := "user-create-test"
    ctx := auth.WithContext(context.Background(), auth.UID(uid), nil)

    params := &task.CreateTaskParams{
        Title: "Test Task",
    }
    
    resp, err := task.Create(ctx, params)
    require.NoError(t, err)
    assert.Equal(t, "Test Task", resp.Title)
    assert.Equal(t, "TODO", resp.Status)
    assert.NotEmpty(t, resp.ID)
}

func TestUpdate(t *testing.T) {

    uid := "user-update-test"

    ctx := auth.WithContext(context.Background(), auth.UID(uid), nil)



    // Create

    resp, err := task.Create(ctx, &task.CreateTaskParams{Title: "To Update"})

    require.NoError(t, err)



    // Update

    status := "DONE"
    err = task.Update(ctx, resp.ID, &task.UpdateTaskParams{Status: &status})

    require.NoError(t, err)



    // Verify list

    list, err := task.List(ctx)

    require.NoError(t, err)

    assert.Equal(t, "DONE", list.Tasks[0].Status)

}



func TestList(t *testing.T) {

    uid := "user-list-test"

    ctx := auth.WithContext(context.Background(), auth.UID(uid), nil)



    // Helper to create

    task.Create(ctx, &task.CreateTaskParams{Title: "Task 1"})

    task.Create(ctx, &task.CreateTaskParams{Title: "Task 2"})



    resp, err := task.List(ctx)

    require.NoError(t, err)

    assert.Len(t, resp.Tasks, 2)

}


