// Package integration holds tests that run against a real PostgreSQL database.
//
// Set TEST_DATABASE_URL to a database with migrations applied (e.g. the docker compose one);
// the tests are skipped otherwise. They create their own rows and clean up after themselves.
package integration

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rosa/go-orderflow-api/internal/domain"
	"github.com/rosa/go-orderflow-api/internal/repository/postgres"
	"github.com/rosa/go-orderflow-api/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type env struct {
	pool     *pgxpool.Pool
	orders   *service.OrderService
	products *postgres.ProductRepository
	userID   int64
}

func setup(t *testing.T) *env {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, url)
	require.NoError(t, err)

	var uid int64
	email := fmt.Sprintf("it-%d@example.com", time.Now().UnixNano())
	require.NoError(t, pool.QueryRow(ctx,
		`INSERT INTO users (email, password_hash, name) VALUES ($1, 'x', 'IT') RETURNING id`, email).Scan(&uid))

	e := &env{
		pool:     pool,
		orders:   service.NewOrderService(postgres.NewOrderRepository(pool), nil, slog.Default()),
		products: postgres.NewProductRepository(pool),
		userID:   uid,
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM orders WHERE user_id = $1`, uid) // cascades items/events
		_, _ = pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, uid)
		pool.Close()
	})
	return e
}

func (e *env) product(t *testing.T, price int64, stock int32) *domain.Product {
	t.Helper()
	p := &domain.Product{Name: "IT product", Price: price, Stock: stock}
	require.NoError(t, e.products.Create(context.Background(), p))
	t.Cleanup(func() {
		_, _ = e.pool.Exec(context.Background(), `DELETE FROM order_items WHERE product_id = $1`, p.ID)
		_, _ = e.pool.Exec(context.Background(), `DELETE FROM products WHERE id = $1`, p.ID)
	})
	return p
}

func (e *env) stock(t *testing.T, id int64) int32 {
	t.Helper()
	var s int32
	require.NoError(t, e.pool.QueryRow(context.Background(), `SELECT stock FROM products WHERE id=$1`, id).Scan(&s))
	return s
}

func (e *env) orderCount(t *testing.T) int {
	t.Helper()
	var n int
	require.NoError(t, e.pool.QueryRow(context.Background(), `SELECT count(*) FROM orders WHERE user_id=$1`, e.userID).Scan(&n))
	return n
}

func TestConcurrentOrdersNeverOversell(t *testing.T) {
	e := setup(t)
	p := e.product(t, 100, 3)

	const attempts = 12
	var wg sync.WaitGroup
	var mu sync.Mutex
	ok, oos := 0, 0
	for i := 0; i < attempts; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := e.orders.PlaceOrder(context.Background(), e.userID, []service.OrderItemInput{{ProductID: p.ID, Quantity: 1}})
			mu.Lock()
			defer mu.Unlock()
			switch {
			case err == nil:
				ok++
			case errors.Is(err, domain.ErrOutOfStock):
				oos++
			default:
				t.Errorf("unexpected error: %v", err)
			}
		}()
	}
	wg.Wait()

	assert.Equal(t, 3, ok)
	assert.Equal(t, attempts-3, oos)
	assert.Equal(t, int32(0), e.stock(t, p.ID))
	assert.Equal(t, 3, e.orderCount(t))
}

func TestOutOfStockRollsBackWholeOrder(t *testing.T) {
	e := setup(t)
	a := e.product(t, 100, 10)
	b := e.product(t, 200, 1)

	_, err := e.orders.PlaceOrder(context.Background(), e.userID, []service.OrderItemInput{
		{ProductID: a.ID, Quantity: 4}, {ProductID: b.ID, Quantity: 2},
	})
	var oosErr *domain.OutOfStockError
	require.ErrorAs(t, err, &oosErr)
	assert.Equal(t, b.ID, oosErr.ProductID)
	assert.Equal(t, int32(1), oosErr.Available)

	assert.Equal(t, int32(10), e.stock(t, a.ID), "earlier deduction rolled back")
	assert.Equal(t, int32(1), e.stock(t, b.ID))
	assert.Equal(t, 0, e.orderCount(t))
}

func TestPlaceCancelAndPriceSnapshot(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	p := e.product(t, 1500, 5)

	o, err := e.orders.PlaceOrder(ctx, e.userID, []service.OrderItemInput{{ProductID: p.ID, Quantity: 2}})
	require.NoError(t, err)
	assert.Equal(t, int64(3000), o.TotalAmount)
	assert.Equal(t, int32(3), e.stock(t, p.ID))

	// Changing the price later must not affect the stored order.
	upd := &domain.Product{ID: p.ID, Name: p.Name, Price: 9999, Stock: 3}
	require.NoError(t, e.products.Update(ctx, upd))
	got, err := e.orders.Get(ctx, e.userID, o.ID)
	require.NoError(t, err)
	assert.Equal(t, int64(1500), got.Items[0].UnitPrice)
	require.Len(t, got.Events, 1)
	assert.Equal(t, domain.EventCreated, got.Events[0].EventType)

	cancelled, err := e.orders.Cancel(ctx, e.userID, o.ID)
	require.NoError(t, err)
	assert.Equal(t, domain.StatusCancelled, cancelled.Status)
	assert.Equal(t, int32(5), e.stock(t, p.ID))
	assert.Len(t, cancelled.Events, 2)

	_, err = e.orders.Cancel(ctx, e.userID, o.ID)
	assert.ErrorIs(t, err, domain.ErrInvalidTransition)
	assert.Equal(t, int32(5), e.stock(t, p.ID))
}
