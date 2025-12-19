package domain_test

import (
	"testing"

	"encore.app/user/domain"
	"github.com/stretchr/testify/assert"
)

func TestNewUser(t *testing.T) {
	u, err := domain.NewUser("test@test.com", "hash", "Name")
	assert.NoError(t, err)
	assert.Equal(t, "test@test.com", u.Email)
}
