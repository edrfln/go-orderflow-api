package service

import (
	"context"
	"fmt"
	"log/slog"
	"slices"

	"github.com/rosa/go-orderflow-api/internal/domain"
	"github.com/rosa/go-orderflow-api/internal/repository"
)

const (
	maxItemsPerOrder = 50
	maxItemQuantity  = 1000
)

// OrderPublisher is notified after an order has been committed (e.g. to enqueue a background job).
type OrderPublisher interface {
	PublishOrderPlaced(ctx context.Context, o *domain.Order) error
}

// NopPublisher ignores notifications.
type NopPublisher struct{}

// PublishOrderPlaced implements OrderPublisher.
func (NopPublisher) PublishOrderPlaced(context.Context, *domain.Order) error { return nil }

// OrderItemInput is one requested line of a new order.
type OrderItemInput struct {
	ProductID int64
	Quantity  int32
}

// OrderService implements order placement, cancellation and status management.
type OrderService struct {
	orders    repository.OrderRepository
	publisher OrderPublisher
	log       *slog.Logger
}

// NewOrderService creates an OrderService.
func NewOrderService(orders repository.OrderRepository, pub OrderPublisher, log *slog.Logger) *OrderService {
	if pub == nil {
		pub = NopPublisher{}
	}
	return &OrderService{orders: orders, publisher: pub, log: log}
}

// PlaceOrder creates an order for the user. Stock reduction, price snapshot, the order rows and
// the "created" event happen in one transaction: any failure (e.g. out of stock) rolls back all.
func (s *OrderService) PlaceOrder(ctx context.Context, userID int64, in []OrderItemInput) (*domain.Order, error) {
	items, err := normalizeItems(in)
	if err != nil {
		return nil, err
	}

	order := &domain.Order{UserID: userID}
	err = s.orders.InTx(ctx, func(tx repository.OrderTx) error {
		o := &domain.Order{UserID: userID}
		for _, it := range items {
			p, err := tx.DeductStock(ctx, it.ProductID, it.Quantity)
			if err != nil {
				return err
			}
			o.Items = append(o.Items, domain.OrderItem{ProductID: it.ProductID, Quantity: it.Quantity, UnitPrice: p.Price})
			o.TotalAmount += p.Price * int64(it.Quantity)
		}
		if err := tx.CreateOrder(ctx, o); err != nil {
			return err
		}
		if err := tx.AddEvent(ctx, o.ID, domain.EventCreated, map[string]any{"total_amount": o.TotalAmount}); err != nil {
			return err
		}
		order = o
		return nil
	})
	if err != nil {
		return nil, err
	}

	// The order is committed; a publish failure must not fail the request.
	if err := s.publisher.PublishOrderPlaced(ctx, order); err != nil {
		s.log.Error("publish order placed", "order_id", order.ID, "error", err)
	}
	return order, nil
}

// normalizeItems validates input, merges duplicate products and sorts by product id so that
// concurrent orders always lock product rows in the same order (avoids deadlocks).
func normalizeItems(in []OrderItemInput) ([]OrderItemInput, error) {
	if len(in) == 0 || len(in) > maxItemsPerOrder {
		return nil, fmt.Errorf("%w: order must have 1-%d items", domain.ErrValidation, maxItemsPerOrder)
	}
	merged := map[int64]int64{}
	for _, it := range in {
		if it.ProductID <= 0 || it.Quantity <= 0 {
			return nil, fmt.Errorf("%w: product_id and quantity must be positive", domain.ErrValidation)
		}
		merged[it.ProductID] += int64(it.Quantity)
	}
	out := make([]OrderItemInput, 0, len(merged))
	for id, q := range merged {
		if q > maxItemQuantity {
			return nil, fmt.Errorf("%w: quantity per product must be <= %d", domain.ErrValidation, maxItemQuantity)
		}
		out = append(out, OrderItemInput{ProductID: id, Quantity: int32(q)})
	}
	slices.SortFunc(out, func(a, b OrderItemInput) int { return int(a.ProductID - b.ProductID) })
	return out, nil
}

// Get returns a customer's own order with items and events. Other users' orders look missing.
func (s *OrderService) Get(ctx context.Context, userID, orderID int64) (*domain.Order, error) {
	o, err := s.orders.Get(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if o.UserID != userID {
		return nil, domain.ErrNotFound
	}
	return o, nil
}

// ListMine returns the user's orders.
func (s *OrderService) ListMine(ctx context.Context, userID int64, limit, offset int) ([]domain.Order, int64, error) {
	return s.orders.ListByUser(ctx, userID, limit, offset)
}

// ListAll returns all orders, optionally filtered by status (admin).
func (s *OrderService) ListAll(ctx context.Context, status string, limit, offset int) ([]domain.Order, int64, error) {
	if status != "" && !domain.OrderStatus(status).Valid() {
		return nil, 0, fmt.Errorf("%w: unknown status", domain.ErrValidation)
	}
	return s.orders.ListAll(ctx, status, limit, offset)
}

// Cancel lets a customer cancel their own pending order and restores its stock.
func (s *OrderService) Cancel(ctx context.Context, userID, orderID int64) (*domain.Order, error) {
	err := s.orders.InTx(ctx, func(tx repository.OrderTx) error {
		o, err := tx.GetOrderForUpdate(ctx, orderID)
		if err != nil {
			return err
		}
		if o.UserID != userID {
			return domain.ErrNotFound
		}
		if o.Status != domain.StatusPending {
			return fmt.Errorf("%w: only pending orders can be cancelled", domain.ErrInvalidTransition)
		}
		return transition(ctx, tx, o, domain.StatusCancelled)
	})
	if err != nil {
		return nil, err
	}
	return s.orders.Get(ctx, orderID)
}

// UpdateStatus moves an order to a new status following the state machine (admin).
func (s *OrderService) UpdateStatus(ctx context.Context, orderID int64, to domain.OrderStatus) (*domain.Order, error) {
	if !to.Valid() {
		return nil, fmt.Errorf("%w: unknown status", domain.ErrValidation)
	}
	err := s.orders.InTx(ctx, func(tx repository.OrderTx) error {
		o, err := tx.GetOrderForUpdate(ctx, orderID)
		if err != nil {
			return err
		}
		if !o.Status.CanTransitionTo(to) {
			return fmt.Errorf("%w: %s -> %s", domain.ErrInvalidTransition, o.Status, to)
		}
		return transition(ctx, tx, o, to)
	})
	if err != nil {
		return nil, err
	}
	return s.orders.Get(ctx, orderID)
}

// transition applies a validated status change, restoring stock when cancelling.
func transition(ctx context.Context, tx repository.OrderTx, o *domain.Order, to domain.OrderStatus) error {
	if to == domain.StatusCancelled {
		items := slices.Clone(o.Items)
		slices.SortFunc(items, func(a, b domain.OrderItem) int { return int(a.ProductID - b.ProductID) })
		for _, it := range items {
			if err := tx.RestoreStock(ctx, it.ProductID, it.Quantity); err != nil {
				return err
			}
		}
	}
	if err := tx.UpdateStatus(ctx, o.ID, to); err != nil {
		return err
	}
	return tx.AddEvent(ctx, o.ID, domain.EventStatusChanged, map[string]any{"from": o.Status, "to": to})
}
