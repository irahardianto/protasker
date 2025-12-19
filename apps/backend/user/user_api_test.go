package user_test

import (
	"context"
	"testing"

	"encore.app/user"
	"github.com/stretchr/testify/assert"
)

func TestUpdateProfile(t *testing.T) {
	// Register first
	req := &user.RegisterRequest{
		Email: "update@test.com", Password: "password123", Name: "Old Name",
	}
	_ = user.Register(context.Background(), req)

	// Update
	// Need ID. But UpdateProfile usually takes ID from context (Auth middleware).
	// Since we don't have auth middleware yet, we might pass ID or email?
	// The PRD doesn't specify auth middleware details yet.
	// We'll assume a request object that includes ID for now, or just Email to identify.

	updateReq := &user.UpdateProfileRequest{
		Email:       "update@test.com", // Identify by email for now
		DisplayName: "New Name",
	}

	err := user.UpdateProfile(context.Background(), updateReq)
	assert.NoError(t, err)

	// Verify
	// Need a GetUser method or verify via Login?
	// Or check DB directly?
	// Let's add GetUser for test?
}
