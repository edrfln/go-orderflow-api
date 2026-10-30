package auth

import (
	"testing"
	"time"

	"github.com/rosa/go-orderflow-api/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPassword(t *testing.T) {
	h, err := HashPassword("s3cret-pass")
	require.NoError(t, err)
	assert.True(t, CheckPassword(h, "s3cret-pass"))
	assert.False(t, CheckPassword(h, "wrong"))
}

func TestTokenRoundTrip(t *testing.T) {
	m := NewTokenManager("0123456789abcdef", time.Minute)
	tok, _, err := m.Generate(42, domain.RoleAdmin)
	require.NoError(t, err)
	c, err := m.Parse(tok)
	require.NoError(t, err)
	assert.Equal(t, int64(42), c.UserID)
	assert.Equal(t, domain.RoleAdmin, c.Role)
}

func TestTokenRejected(t *testing.T) {
	m := NewTokenManager("0123456789abcdef", time.Minute)
	tok, _, _ := m.Generate(1, domain.RoleCustomer)

	_, err := NewTokenManager("another-secret-xyz", time.Minute).Parse(tok)
	assert.ErrorIs(t, err, domain.ErrUnauthorized, "wrong secret")

	m.now = func() time.Time { return time.Now().Add(2 * time.Minute) }
	_, err = m.Parse(tok)
	assert.ErrorIs(t, err, domain.ErrUnauthorized, "expired")

	_, err = m.Parse("garbage")
	assert.ErrorIs(t, err, domain.ErrUnauthorized)
}
