package domain

import (
	"encoding/json"
	"fmt"
	"time"
)

// OrderStatus is the lifecycle state of an order.
type OrderStatus string

// Order statuses.
const (
	StatusPending   OrderStatus = "pending"
	StatusPaid      OrderStatus = "paid"
	StatusShipped   OrderStatus = "shipped"
	StatusCompleted OrderStatus = "completed"
	StatusCancelled OrderStatus = "cancelled"
)

// allowedTransitions is the order state machine.
var allowedTransitions = map[OrderStatus][]OrderStatus{
	StatusPending: {StatusPaid, StatusCancelled},
	StatusPaid:    {StatusShipped, StatusCancelled},
	StatusShipped: {StatusCompleted},
}

// Valid reports whether s is a known status.
func (s OrderStatus) Valid() bool {
	switch s {
	case StatusPending, StatusPaid, StatusShipped, StatusCompleted, StatusCancelled:
		return true
	}
	return false
}

// CanTransitionTo reports whether the state machine allows moving from s to next.
func (s OrderStatus) CanTransitionTo(next OrderStatus) bool {
	for _, a := range allowedTransitions[s] {
		if a == next {
			return true
		}
	}
	return false
}

// Order is a customer purchase. Amounts are in the smallest currency unit.
type Order struct {
	ID          int64        `json:"id"`
	UserID      int64        `json:"user_id"`
	Status      OrderStatus  `json:"status"`
	TotalAmount int64        `json:"total_amount"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
	Items       []OrderItem  `json:"items,omitempty"`
	Events      []OrderEvent `json:"events,omitempty"`
}

// OrderItem is a line of an order; UnitPrice is the price snapshot at order time.
type OrderItem struct {
	ID        int64 `json:"id"`
	ProductID int64 `json:"product_id"`
	Quantity  int32 `json:"quantity"`
	UnitPrice int64 `json:"unit_price"`
}

// Order event types.
const (
	EventCreated          = "created"
	EventStatusChanged    = "status_changed"
	EventConfirmationSent = "confirmation_sent"
)

// OrderEvent is an entry in an order's audit log.
type OrderEvent struct {
	ID        int64           `json:"id"`
	OrderID   int64           `json:"order_id"`
	EventType string          `json:"event_type"`
	Payload   json.RawMessage `json:"payload,omitempty" swaggertype:"object"`
	CreatedAt time.Time       `json:"created_at"`
}

// OutOfStockError reports which product lacks stock. It matches ErrOutOfStock via errors.Is.
type OutOfStockError struct {
	ProductID int64
	Available int32
}

func (e *OutOfStockError) Error() string {
	return fmt.Sprintf("Product %d has only %d left", e.ProductID, e.Available)
}

// Is makes errors.Is(err, ErrOutOfStock) true.
func (e *OutOfStockError) Is(target error) bool { return target == ErrOutOfStock }
