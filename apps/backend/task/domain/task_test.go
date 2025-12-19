package domain_test

import (
	"testing"
	"encore.app/task/domain"
	"github.com/stretchr/testify/assert"
)

func TestNewTask(t *testing.T) {
	task, err := domain.NewTask("user-1", "Buy Milk", nil)
	assert.NoError(t, err)
	assert.Equal(t, "Buy Milk", task.Title)
	assert.Equal(t, domain.StatusTodo, task.Status)
	assert.NotEmpty(t, task.ID)
}

func TestNewTask_EmptyTitle(t *testing.T) {
	_, err := domain.NewTask("user-1", "", nil)
	assert.Error(t, err)
}
