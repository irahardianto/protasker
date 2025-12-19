package domain

import (
	"errors"
	"time"
    "github.com/google/uuid"
)

type TaskStatus string

const (
	StatusTodo TaskStatus = "TODO"
	StatusDone TaskStatus = "DONE"
)

var ErrTaskNotFound = errors.New("task not found")

type Task struct {
	ID          string
	UserID      string
	ListID      *string
	Title       string
    Description string
	Status      TaskStatus
    Priority    int
    DueDate     *time.Time
    TagIDs      []string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func NewTask(userID, title string, listID *string) (*Task, error) {
	if title == "" {
		return nil, errors.New("title required")
	}
	return &Task{
		ID:        uuid.NewString(), 
		UserID:    userID,
		ListID:    listID,
		Title:     title,
		Status:    StatusTodo,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}, nil
}
