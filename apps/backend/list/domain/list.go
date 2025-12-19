package domain

import (
    "time"
    "errors"
    "github.com/google/uuid"
)

type List struct {
	ID        string
	UserID    string
	Title     string
	Color     string
	CreatedAt time.Time
}

func NewList(userID, title string) (*List, error) {
    if title == "" {
        return nil, errors.New("title is required")
    }
    return &List{
        ID: uuid.NewString(),
        UserID: userID,
        Title: title,
        Color: "indigo", // Default
        CreatedAt: time.Now(),
    }, nil
}
