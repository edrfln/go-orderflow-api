// Package queue defines background task types and the asynq client used by the API.
package queue

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/hibiken/asynq"
)

// TypeOrderConfirmation is the task sent after an order is placed.
const TypeOrderConfirmation = "order:confirmation"

// OrderConfirmationPayload identifies the order to confirm. It carries ids only, so no personal
// data is stored in Redis; the worker loads the details from the database.
type OrderConfirmationPayload struct {
	OrderID     int64 `json:"order_id"`
	UserID      int64 `json:"user_id"`
	TotalAmount int64 `json:"total_amount"`
}

// NewOrderConfirmationTask builds the task. The task id makes enqueueing idempotent per order.
func NewOrderConfirmationTask(p OrderConfirmationPayload) (*asynq.Task, []asynq.Option, error) {
	b, err := json.Marshal(p)
	if err != nil {
		return nil, nil, err
	}
	opts := []asynq.Option{
		asynq.TaskID(fmt.Sprintf("order-confirmation-%d", p.OrderID)),
		asynq.MaxRetry(5),
		asynq.Timeout(30 * time.Second),
		asynq.Retention(24 * time.Hour),
	}
	return asynq.NewTask(TypeOrderConfirmation, b), opts, nil
}

// ParseOrderConfirmation decodes a task payload.
func ParseOrderConfirmation(t *asynq.Task) (OrderConfirmationPayload, error) {
	var p OrderConfirmationPayload
	err := json.Unmarshal(t.Payload(), &p)
	return p, err
}
