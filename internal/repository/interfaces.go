// Package repository defines persistence interfaces used by services.
package repository

import (
	"context"

	"github.com/rosa/go-orderflow-api/internal/domain"
)

// UserRepository persists users. Create returns domain.ErrEmailTaken on duplicates;
// lookups return domain.ErrNotFound.
type UserRepository interface {
	Create(ctx context.Context, u *domain.User) error
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
	GetByID(ctx context.Context, id int64) (*domain.User, error)
}
