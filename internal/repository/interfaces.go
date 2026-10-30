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

// OrderTx is the set of operations available inside one database transaction.
type OrderTx interface {
	// DeductStock atomically reduces stock. It returns the product (for its current price),
	// a *domain.OutOfStockError when stock is insufficient, or domain.ErrNotFound.
	DeductStock(ctx context.Context, productID int64, qty int32) (*domain.Product, error)
	RestoreStock(ctx context.Context, productID int64, qty int32) error
	// CreateOrder inserts the order and its items, filling IDs and timestamps.
	CreateOrder(ctx context.Context, o *domain.Order) error
	// GetOrderForUpdate locks and returns the order with its items, or domain.ErrNotFound.
	GetOrderForUpdate(ctx context.Context, id int64) (*domain.Order, error)
	UpdateStatus(ctx context.Context, id int64, status domain.OrderStatus) error
	AddEvent(ctx context.Context, orderID int64, eventType string, payload any) error
}

// OrderRepository persists orders.
type OrderRepository interface {
	// InTx runs fn in a transaction; it commits if fn returns nil and rolls back otherwise.
	InTx(ctx context.Context, fn func(tx OrderTx) error) error
	// Get returns an order with its items and events, or domain.ErrNotFound.
	Get(ctx context.Context, id int64) (*domain.Order, error)
	// ListByUser returns a user's orders (without items) and the total count.
	ListByUser(ctx context.Context, userID int64, limit, offset int) ([]domain.Order, int64, error)
	// ListAll returns all orders, optionally filtered by status ("" = any), and the total count.
	ListAll(ctx context.Context, status string, limit, offset int) ([]domain.Order, int64, error)
}

// OrderEventRecorder records order events outside of an order transaction.
type OrderEventRecorder interface {
	// RecordEventOnce stores the event unless the order already has one of that type.
	// It reports whether a new event was written.
	RecordEventOnce(ctx context.Context, orderID int64, eventType string, payload any) (bool, error)
}
