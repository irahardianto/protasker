package user

import (
	"context"
	"encore.dev/beta/auth"
)

//encore:authhandler
func AuthHandler(ctx context.Context, token string) (auth.UID, error) {
	// Simple mock auth for MVP
	if token == "dummy-token" {
		return "user-1", nil
	}
    // Allow any token as user ID for testing/dev flexibility if needed, 
    // or return error.
	return auth.UID(token), nil
}
