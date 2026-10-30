package service

import (
	"context"
	"log/slog"
	"maps"
	"testing"

	"github.com/rosa/go-orderflow-api/internal/domain"
	"github.com/rosa/go-orderflow-api/internal/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeOrders is an in-memory OrderRepository whose InTx rolls back state on error.
type fakeOrders struct {
	stock  map[int64]int32
	price  map[int64]int64
	orders map[int64]*domain.Order
	events []string
	nextID int64
}

func newFakeOrders() *fakeOrders {
	return &fakeOrders{
		stock:  map[int64]int32{1: 5, 2: 1},
		price:  map[int64]int64{1: 1000, 2: 250},
		orders: map[int64]*domain.Order{},
	}
}

func (f *fakeOrders) InTx(_ context.Context, fn func(repository.OrderTx) error) error {
	stock, events, nextID := maps.Clone(f.stock), append([]string(nil), f.events...), f.nextID
	orders := map[int64]*domain.Order{}
	for k, v := range f.orders {
		cp := *v
		orders[k] = &cp
	}
	if err := fn(f); err != nil {
		f.stock, f.events, f.nextID, f.orders = stock, events, nextID, orders
		return err
	}
	return nil
}

func (f *fakeOrders) DeductStock(_ context.Context, id int64, qty int32) (*domain.Product, error) {
	have, ok := f.stock[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	if have < qty {
		return nil, &domain.OutOfStockError{ProductID: id, Available: have}
	}
	f.stock[id] = have - qty
	return &domain.Product{ID: id, Price: f.price[id]}, nil
}

func (f *fakeOrders) RestoreStock(_ context.Context, id int64, qty int32) error {
	f.stock[id] += qty
	return nil
}

func (f *fakeOrders) CreateOrder(_ context.Context, o *domain.Order) error {
	f.nextID++
	o.ID, o.Status = f.nextID, domain.StatusPending
	cp := *o
	f.orders[o.ID] = &cp
	return nil
}

func (f *fakeOrders) GetOrderForUpdate(_ context.Context, id int64) (*domain.Order, error) {
	return f.Get(context.Background(), id)
}

func (f *fakeOrders) UpdateStatus(_ context.Context, id int64, s domain.OrderStatus) error {
	f.orders[id].Status = s
	return nil
}

func (f *fakeOrders) AddEvent(_ context.Context, _ int64, t string, _ any) error {
	f.events = append(f.events, t)
	return nil
}

func (f *fakeOrders) Get(_ context.Context, id int64) (*domain.Order, error) {
	if o, ok := f.orders[id]; ok {
		cp := *o
		return &cp, nil
	}
	return nil, domain.ErrNotFound
}

func (f *fakeOrders) ListByUser(context.Context, int64, int, int) ([]domain.Order, int64, error) {
	return nil, 0, nil
}

func (f *fakeOrders) ListAll(context.Context, string, int, int) ([]domain.Order, int64, error) {
	return nil, 0, nil
}

type countingPublisher struct{ n int }

func (p *countingPublisher) PublishOrderPlaced(context.Context, *domain.Order) error {
	p.n++
	return nil
}

func newOrderSvc() (*OrderService, *fakeOrders, *countingPublisher) {
	f, p := newFakeOrders(), &countingPublisher{}
	return NewOrderService(f, p, slog.Default()), f, p
}

func TestPlaceOrderSnapshotsPriceAndReducesStock(t *testing.T) {
	s, f, pub := newOrderSvc()
	o, err := s.PlaceOrder(context.Background(), 7, []OrderItemInput{{1, 2}, {2, 1}, {1, 1}}) // product 1 merged to qty 3
	require.NoError(t, err)

	assert.Equal(t, int64(3*1000+250), o.TotalAmount)
	assert.Len(t, o.Items, 2)
	assert.Equal(t, int32(2), f.stock[1])
	assert.Equal(t, int32(0), f.stock[2])
	assert.Equal(t, []string{domain.EventCreated}, f.events)
	assert.Equal(t, 1, pub.n)
}

func TestPlaceOrderOutOfStockRollsBackEverything(t *testing.T) {
	s, f, pub := newOrderSvc()
	// product 1 deducts fine (sorted first), product 2 lacks stock -> whole order must roll back.
	_, err := s.PlaceOrder(context.Background(), 7, []OrderItemInput{{1, 2}, {2, 5}})

	var oos *domain.OutOfStockError
	require.ErrorAs(t, err, &oos)
	assert.ErrorIs(t, err, domain.ErrOutOfStock)
	assert.Equal(t, int32(5), f.stock[1], "stock of earlier item restored")
	assert.Equal(t, int32(1), f.stock[2])
	assert.Empty(t, f.orders)
	assert.Empty(t, f.events)
	assert.Equal(t, 0, pub.n, "no job for a failed order")
}

func TestPlaceOrderValidation(t *testing.T) {
	s, _, _ := newOrderSvc()
	for _, in := range [][]OrderItemInput{nil, {{1, 0}}, {{0, 1}}, {{1, -1}}, {{1, 600}, {1, 600}}} {
		_, err := s.PlaceOrder(context.Background(), 7, in)
		assert.ErrorIs(t, err, domain.ErrValidation, "%v", in)
	}
}

func TestPlaceOrderUnknownProduct(t *testing.T) {
	s, _, _ := newOrderSvc()
	_, err := s.PlaceOrder(context.Background(), 7, []OrderItemInput{{99, 1}})
	assert.ErrorIs(t, err, domain.ErrNotFound)
}

func TestCancelRestoresStockOnlyForOwnerWhilePending(t *testing.T) {
	s, f, _ := newOrderSvc()
	ctx := context.Background()
	o, _ := s.PlaceOrder(ctx, 7, []OrderItemInput{{1, 2}})

	_, err := s.Cancel(ctx, 8, o.ID)
	assert.ErrorIs(t, err, domain.ErrNotFound, "other user's order looks missing")
	assert.Equal(t, int32(3), f.stock[1])

	got, err := s.Cancel(ctx, 7, o.ID)
	require.NoError(t, err)
	assert.Equal(t, domain.StatusCancelled, got.Status)
	assert.Equal(t, int32(5), f.stock[1])

	_, err = s.Cancel(ctx, 7, o.ID)
	assert.ErrorIs(t, err, domain.ErrInvalidTransition)
	assert.Equal(t, int32(5), f.stock[1], "no double restore")
}

func TestAdminStatusFlow(t *testing.T) {
	s, f, _ := newOrderSvc()
	ctx := context.Background()
	o, _ := s.PlaceOrder(ctx, 7, []OrderItemInput{{1, 1}})

	_, err := s.UpdateStatus(ctx, o.ID, domain.StatusShipped)
	assert.ErrorIs(t, err, domain.ErrInvalidTransition)

	for _, st := range []domain.OrderStatus{domain.StatusPaid, domain.StatusShipped, domain.StatusCompleted} {
		got, err := s.UpdateStatus(ctx, o.ID, st)
		require.NoError(t, err)
		assert.Equal(t, st, got.Status)
	}
	_, err = s.UpdateStatus(ctx, o.ID, domain.StatusCancelled)
	assert.ErrorIs(t, err, domain.ErrInvalidTransition)
	assert.Equal(t, int32(4), f.stock[1])

	// Cancelling a paid order restores stock too.
	o2, _ := s.PlaceOrder(ctx, 7, []OrderItemInput{{1, 2}})
	_, _ = s.UpdateStatus(ctx, o2.ID, domain.StatusPaid)
	_, err = s.UpdateStatus(ctx, o2.ID, domain.StatusCancelled)
	require.NoError(t, err)
	assert.Equal(t, int32(4), f.stock[1])
}
