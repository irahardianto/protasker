package domain

import "errors"

type User struct {
	ID           string
	Email        string
	PasswordHash string
	DisplayName  string
}

func NewUser(email, hash, name string) (*User, error) {
	if email == "" {
		return nil, errors.New("invalid email")
	}
	return &User{Email: email, PasswordHash: hash, DisplayName: name}, nil
}
