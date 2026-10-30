package postgres

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rosa/go-orderflow-api/internal/domain"
	"github.com/rosa/go-orderflow-api/internal/repository"
	"github.com/rosa/go-orderflow-api/internal/repository/sqlc"
)

// OrderRepository is the Postgres-backed order store.
type OrderRepository struct {
	pool *pgxpool.Pool
	q    *sqlc.Queries
}

// NewOrderRepository creates an OrderRepository.
func NewOrderRepository(pool *pgxpool.Pool) *OrderRepository {
	return &OrderRepository{pool: pool, q: sqlc.New(pool)}
}

// InTx implements repository.OrderRepository.
func (r *OrderRepository) InTx(ctx context.Context, fn func(tx repository.OrderTx) error) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	// Rollback is a no-op after a successful commit.
	defer func() { _ = tx.Rollback(ctx) }()

	if err := fn(&orderTx{q: r.q.WithTx(tx)}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *OrderRepository) Get(ctx context.Context, id int64) (*domain.Order, error) {
	row, err := r.q.GetOrderByID(ctx, id)
	if err != nil {
		return nil, mapErr(err)
	}
	o := toOrder(row)
	items, err := r.q.ListOrderItemsByOrderID(ctx, id)
	if err != nil {
		return nil, err
	}
	o.Items = toItems(items)
	events, err := r.q.ListOrderEventsByOrderID(ctx, id)
	if err != nil {
		return nil, err
	}
	o.Events = make([]domain.OrderEvent, 0, len(events))
	for _, e := range events {
		o.Events = append(o.Events, domain.OrderEvent{
			ID: e.ID, OrderID: e.OrderID, EventType: e.EventType,
			Payload: json.RawMessage(e.Payload), CreatedAt: e.CreatedAt.Time,
		})
	}
	return o, nil
}

func (r *OrderRepository) ListByUser(ctx context.Context, userID int64, limit, offset int) ([]domain.Order, int64, error) {
	total, err := r.q.CountOrdersByUserID(ctx, userID)
	if err != nil {
		return nil, 0, err
	}
	rows, err := r.q.ListOrdersByUserID(ctx, sqlc.ListOrdersByUserIDParams{
		UserID: userID, PageLimit: int32(limit), PageOffset: int32(offset),
	})
	if err != nil {
		return nil, 0, err
	}
	return toOrders(rows), total, nil
}

func (r *OrderRepository) ListAll(ctx context.Context, status string, limit, offset int) ([]domain.Order, int64, error) {
	total, err := r.q.CountAllOrders(ctx, status)
	if err != nil {
		return nil, 0, err
	}
	rows, err := r.q.ListAllOrders(ctx, sqlc.ListAllOrdersParams{
		Status: status, PageLimit: int32(limit), PageOffset: int32(offset),
	})
	if err != nil {
		return nil, 0, err
	}
	return toOrders(rows), total, nil
}

type orderTx struct {
	q *sqlc.Queries
}

func (t *orderTx) DeductStock(ctx context.Context, productID int64, qty int32) (*domain.Product, error) {
	row, err := t.q.DeductProductStock(ctx, sqlc.DeductProductStockParams{ID: productID, Quantity: qty})
	if err == nil {
		return toProduct(row), nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	// No row updated: either the product does not exist (or is deleted) or stock is too low.
	cur, err := t.q.GetProductByID(ctx, productID)
	if err != nil {
		return nil, mapErr(err)
	}
	return nil, &domain.OutOfStockError{ProductID: productID, Available: cur.Stock}
}

func (t *orderTx) RestoreStock(ctx context.Context, productID int64, qty int32) error {
	return t.q.RestoreProductStock(ctx, sqlc.RestoreProductStockParams{ID: productID, Quantity: qty})
}

func (t *orderTx) CreateOrder(ctx context.Context, o *domain.Order) error {
	row, err := t.q.CreateOrder(ctx, sqlc.CreateOrderParams{UserID: o.UserID, TotalAmount: o.TotalAmount})
	if err != nil {
		return err
	}
	items := o.Items
	*o = *toOrder(row)
	o.Items = make([]domain.OrderItem, 0, len(items))
	for _, it := range items {
		ir, err := t.q.CreateOrderItem(ctx, sqlc.CreateOrderItemParams{
			OrderID: o.ID, ProductID: it.ProductID, Quantity: it.Quantity, UnitPrice: it.UnitPrice,
		})
		if err != nil {
			return err
		}
		o.Items = append(o.Items, toItem(ir))
	}
	return nil
}

func (t *orderTx) GetOrderForUpdate(ctx context.Context, id int64) (*domain.Order, error) {
	row, err := t.q.GetOrderByIDForUpdate(ctx, id)
	if err != nil {
		return nil, mapErr(err)
	}
	o := toOrder(row)
	items, err := t.q.ListOrderItemsByOrderID(ctx, id)
	if err != nil {
		return nil, err
	}
	o.Items = toItems(items)
	return o, nil
}

func (t *orderTx) UpdateStatus(ctx context.Context, id int64, status domain.OrderStatus) error {
	_, err := t.q.UpdateOrderStatus(ctx, sqlc.UpdateOrderStatusParams{ID: id, Status: string(status)})
	return mapErr(err)
}

func (t *orderTx) AddEvent(ctx context.Context, orderID int64, eventType string, payload any) error {
	var raw []byte
	if payload != nil {
		var err error
		if raw, err = json.Marshal(payload); err != nil {
			return err
		}
	}
	_, err := t.q.CreateOrderEvent(ctx, sqlc.CreateOrderEventParams{OrderID: orderID, EventType: eventType, Payload: raw})
	return err
}

func toOrder(r sqlc.Order) *domain.Order {
	return &domain.Order{
		ID: r.ID, UserID: r.UserID, Status: domain.OrderStatus(r.Status), TotalAmount: r.TotalAmount,
		CreatedAt: r.CreatedAt.Time, UpdatedAt: r.UpdatedAt.Time,
	}
}

func toOrders(rows []sqlc.Order) []domain.Order {
	out := make([]domain.Order, 0, len(rows))
	for _, r := range rows {
		out = append(out, *toOrder(r))
	}
	return out
}

func toItem(r sqlc.OrderItem) domain.OrderItem {
	return domain.OrderItem{ID: r.ID, ProductID: r.ProductID, Quantity: r.Quantity, UnitPrice: r.UnitPrice}
}

func toItems(rows []sqlc.OrderItem) []domain.OrderItem {
	out := make([]domain.OrderItem, 0, len(rows))
	for _, r := range rows {
		out = append(out, toItem(r))
	}
	return out
}

// RecordEventOnce implements repository.OrderEventRecorder.
func (r *OrderRepository) RecordEventOnce(ctx context.Context, orderID int64, eventType string, payload any) (bool, error) {
	var raw []byte
	if payload != nil {
		var err error
		if raw, err = json.Marshal(payload); err != nil {
			return false, err
		}
	}
	n, err := r.q.CreateOrderEventOnce(ctx, sqlc.CreateOrderEventOnceParams{OrderID: orderID, EventType: eventType, Payload: raw})
	return n > 0, err
}
