package queue

import (
	"context"
	"errors"

	"github.com/hibiken/asynq"
	"github.com/rosa/go-orderflow-api/internal/domain"
)

// Client enqueues background tasks. It implements service.OrderPublisher.
type Client struct {
	c *asynq.Client
}

// NewClient connects to Redis at addr.
func NewClient(addr string) *Client {
	return &Client{c: asynq.NewClient(asynq.RedisClientOpt{Addr: addr})}
}

// Close releases the Redis connection.
func (c *Client) Close() error { return c.c.Close() }

// PublishOrderPlaced enqueues the confirmation task for a committed order.
func (c *Client) PublishOrderPlaced(ctx context.Context, o *domain.Order) error {
	task, opts, err := NewOrderConfirmationTask(OrderConfirmationPayload{
		OrderID: o.ID, UserID: o.UserID, TotalAmount: o.TotalAmount,
	})
	if err != nil {
		return err
	}
	if _, err := c.c.EnqueueContext(ctx, task, opts...); err != nil && !errors.Is(err, asynq.ErrTaskIDConflict) {
		return err
	}
	return nil
}
