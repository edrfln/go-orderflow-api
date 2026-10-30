package service

import (
	"context"
	"testing"
	"time"

	"github.com/rosa/go-orderflow-api/internal/auth"
	"github.com/rosa/go-orderflow-api/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeUsers struct {
	byEmail map[string]*domain.User
	nextID  int64
}

func newFakeUsers() *fakeUsers { return &fakeUsers{byEmail: map[string]*domain.User{}} }

func (f *fakeUsers) Create(_ context.Context, u *domain.User) error {
	if _, ok := f.byEmail[u.Email]; ok {
		return domain.ErrEmailTaken
	}
	f.nextID++
	u.ID = f.nextID
	cp := *u
	f.byEmail[u.Email] = &cp
	return nil
}

func (f *fakeUsers) GetByEmail(_ context.Context, e string) (*domain.User, error) {
	if u, ok := f.byEmail[e]; ok {
		return u, nil
	}
	return nil, domain.ErrNotFound
}

func (f *fakeUsers) GetByID(_ context.Context, id int64) (*domain.User, error) {
	for _, u := range f.byEmail {
		if u.ID == id {
			return u, nil
		}
	}
	return nil, domain.ErrNotFound
}

func newSvc() *AuthService {
	return NewAuthService(newFakeUsers(), auth.NewTokenManager("0123456789abcdef", time.Minute))
}

func TestRegisterAndLogin(t *testing.T) {
	s, ctx := newSvc(), context.Background()

	u, err := s.Register(ctx, " Rosa@Example.com ", "password123", "Rosa")
	require.NoError(t, err)
	assert.Equal(t, "rosa@example.com", u.Email)
	assert.Equal(t, domain.RoleCustomer, u.Role)
	assert.NotEqual(t, "password123", u.PasswordHash)

	tok, _, err := s.Login(ctx, "rosa@example.com", "password123")
	require.NoError(t, err)
	assert.NotEmpty(t, tok)
}

func TestRegisterDuplicate(t *testing.T) {
	s, ctx := newSvc(), context.Background()
	_, err := s.Register(ctx, "a@b.co", "password123", "A")
	require.NoError(t, err)
	_, err = s.Register(ctx, "a@b.co", "password123", "A")
	assert.ErrorIs(t, err, domain.ErrEmailTaken)
}

func TestLoginFailuresAreIndistinguishable(t *testing.T) {
	s, ctx := newSvc(), context.Background()
	_, _ = s.Register(ctx, "a@b.co", "password123", "A")

	_, _, err := s.Login(ctx, "a@b.co", "wrong-password")
	assert.ErrorIs(t, err, domain.ErrInvalidCredentials)
	_, _, err = s.Login(ctx, "nobody@b.co", "password123")
	assert.ErrorIs(t, err, domain.ErrInvalidCredentials)
}
