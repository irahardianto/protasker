package domain

import (
    "time"
    "errors"
    "github.com/google/uuid"
)

type Tag struct {
	ID        string
	UserID    string
	Name      string
	Color     string
	CreatedAt time.Time
}

func NewTag(userID, name, color string) (*Tag, error) {
    if name == "" {
        return nil, errors.New("name is required")
    }
    return &Tag{
        ID: uuid.NewString(),
        UserID: userID,
        Name: name,
        Color: color,
        CreatedAt: time.Now(),
    }, nil
}
