package domain

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestStatusTransitions(t *testing.T) {
	ok := [][2]OrderStatus{
		{StatusPending, StatusPaid}, {StatusPending, StatusCancelled},
		{StatusPaid, StatusShipped}, {StatusPaid, StatusCancelled},
		{StatusShipped, StatusCompleted},
	}
	for _, c := range ok {
		assert.True(t, c[0].CanTransitionTo(c[1]), "%s -> %s", c[0], c[1])
	}
	bad := [][2]OrderStatus{
		{StatusPending, StatusShipped}, {StatusPending, StatusCompleted}, {StatusPaid, StatusPending},
		{StatusShipped, StatusCancelled}, {StatusCompleted, StatusCancelled},
		{StatusCancelled, StatusPending}, {StatusPending, StatusPending},
	}
	for _, c := range bad {
		assert.False(t, c[0].CanTransitionTo(c[1]), "%s -> %s", c[0], c[1])
	}
}

func TestOutOfStockErrorMatchesSentinel(t *testing.T) {
	err := error(&OutOfStockError{ProductID: 12, Available: 3})
	assert.True(t, errors.Is(err, ErrOutOfStock))
	assert.Equal(t, "Product 12 has only 3 left", err.Error())
}
