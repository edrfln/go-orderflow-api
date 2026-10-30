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

// ProductRepository persists products. Soft-deleted products are invisible to all methods.
type ProductRepository interface {
	Create(ctx context.Context, p *domain.Product) error
	GetByID(ctx context.Context, id int64) (*domain.Product, error)
	List(ctx context.Context, f domain.ProductFilter) ([]domain.Product, int64, error)
	Update(ctx context.Context, p *domain.Product) error
	SoftDelete(ctx context.Context, id int64) error
}
