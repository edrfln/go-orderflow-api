package worker

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	"github.com/hibiken/asynq"
	"github.com/rosa/go-orderflow-api/internal/domain"
	"github.com/rosa/go-orderflow-api/internal/queue"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeUsers struct{ u *domain.User }

func (f fakeUsers) Create(context.Context, *domain.User) error { return nil }
func (f fakeUsers) GetByEmail(context.Context, string) (*domain.User, error) {
	return nil, domain.ErrNotFound
}
func (f fakeUsers) GetByID(context.Context, int64) (*domain.User, error) {
	if f.u == nil {
		return nil, domain.ErrNotFound
	}
	return f.u, nil
}

type fakeEvents struct {
	seen map[string]bool
	err  error
}

func (f *fakeEvents) RecordEventOnce(_ context.Context, orderID int64, typ string, _ any) (bool, error) {
	if f.err != nil {
		return false, f.err
	}
	key := typ + string(rune(orderID))
	if f.seen[key] {
		return false, nil
	}
	f.seen[key] = true
	return true, nil
}

func task(t *testing.T) *asynq.Task {
	tk, _, err := queue.NewOrderConfirmationTask(queue.OrderConfirmationPayload{OrderID: 1, UserID: 2, TotalAmount: 500})
	require.NoError(t, err)
	return tk
}

func TestConfirmationIsIdempotent(t *testing.T) {
	ev := &fakeEvents{seen: map[string]bool{}}
	w := NewOrderWorker(fakeUsers{u: &domain.User{ID: 2, Email: "a@b.co"}}, ev, slog.Default())

	require.NoError(t, w.HandleOrderConfirmation(context.Background(), task(t)))
	require.NoError(t, w.HandleOrderConfirmation(context.Background(), task(t)))
	assert.Len(t, ev.seen, 1)
}

func TestMissingUserSkipsRetry(t *testing.T) {
	w := NewOrderWorker(fakeUsers{}, &fakeEvents{seen: map[string]bool{}}, slog.Default())
	err := w.HandleOrderConfirmation(context.Background(), task(t))
	assert.ErrorIs(t, err, asynq.SkipRetry)
}

func TestTransientErrorIsRetried(t *testing.T) {
	boom := errors.New("db down")
	w := NewOrderWorker(fakeUsers{u: &domain.User{ID: 2}}, &fakeEvents{err: boom}, slog.Default())
	err := w.HandleOrderConfirmation(context.Background(), task(t))
	assert.ErrorIs(t, err, boom)
	assert.NotErrorIs(t, err, asynq.SkipRetry)
}

func TestBadPayloadSkipsRetry(t *testing.T) {
	w := NewOrderWorker(fakeUsers{}, &fakeEvents{}, slog.Default())
	err := w.HandleOrderConfirmation(context.Background(), asynq.NewTask(queue.TypeOrderConfirmation, []byte("nope")))
	assert.ErrorIs(t, err, asynq.SkipRetry)
}
