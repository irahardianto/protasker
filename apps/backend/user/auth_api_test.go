package user_test

import (
	"context"
	"testing"

	"encore.app/user"
	"github.com/stretchr/testify/assert"
)

func TestRegisterAndLogin(t *testing.T) {
	req := &user.RegisterRequest{
		Email: "api@test.com", Password: "password123", Name: "API User",
	}
	err := user.Register(context.Background(), req)
	assert.NoError(t, err)

	loginReq := &user.LoginRequest{Email: "api@test.com", Password: "password123"}
	resp, err := user.Login(context.Background(), loginReq)
	assert.NoError(t, err)
	assert.NotEmpty(t, resp.Token)
}
