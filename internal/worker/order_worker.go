// Package worker contains background task handlers.
package worker

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/hibiken/asynq"
	"github.com/rosa/go-orderflow-api/internal/domain"
	"github.com/rosa/go-orderflow-api/internal/queue"
	"github.com/rosa/go-orderflow-api/internal/repository"
)

// OrderWorker handles order-related background tasks.
type OrderWorker struct {
	users  repository.UserRepository
	events repository.OrderEventRecorder
	log    *slog.Logger
}

// NewOrderWorker creates an OrderWorker.
func NewOrderWorker(users repository.UserRepository, events repository.OrderEventRecorder, log *slog.Logger) *OrderWorker {
	return &OrderWorker{users: users, events: events, log: log}
}

// Register attaches the handlers to an asynq mux.
func (w *OrderWorker) Register(mux *asynq.ServeMux) {
	mux.HandleFunc(queue.TypeOrderConfirmation, w.HandleOrderConfirmation)
}

// HandleOrderConfirmation simulates sending a confirmation email and records a confirmation_sent
// event. It is idempotent: retries or duplicate deliveries record the event only once.
func (w *OrderWorker) HandleOrderConfirmation(ctx context.Context, t *asynq.Task) error {
	p, err := queue.ParseOrderConfirmation(t)
	if err != nil {
		return fmt.Errorf("%w: bad payload: %v", asynq.SkipRetry, err)
	}

	u, err := w.users.GetByID(ctx, p.UserID)
	if errors.Is(err, domain.ErrNotFound) {
		return fmt.Errorf("%w: user %d not found", asynq.SkipRetry, p.UserID)
	}
	if err != nil {
		return err // transient: let asynq retry
	}

	created, err := w.events.RecordEventOnce(ctx, p.OrderID, domain.EventConfirmationSent, map[string]any{
		"to": u.Email, "total_amount": p.TotalAmount,
	})
	if err != nil {
		return err
	}
	if !created {
		w.log.Info("confirmation already sent, skipping", "order_id", p.OrderID)
		return nil
	}
	w.log.Info("sending order confirmation email (simulated)",
		"order_id", p.OrderID, "to", u.Email, "total_amount", p.TotalAmount)
	return nil
}
