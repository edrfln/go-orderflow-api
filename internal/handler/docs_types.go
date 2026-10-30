package handler

import (
	"github.com/rosa/go-orderflow-api/internal/domain"
	"github.com/rosa/go-orderflow-api/internal/httpx"
)

// The types below only describe response envelopes for the Swagger documentation.

// UserEnvelope wraps a user.
type UserEnvelope struct {
	Data domain.User `json:"data"`
}

// TokenEnvelope wraps an access token.
type TokenEnvelope struct {
	Data TokenResponse `json:"data"`
}

// ProductEnvelope wraps a product.
type ProductEnvelope struct {
	Data domain.Product `json:"data"`
}

// ProductListEnvelope wraps a page of products.
type ProductListEnvelope struct {
	Data []domain.Product `json:"data"`
	Meta httpx.PageMeta   `json:"meta"`
}

// OrderEnvelope wraps an order.
type OrderEnvelope struct {
	Data domain.Order `json:"data"`
}

// OrderListEnvelope wraps a page of orders.
type OrderListEnvelope struct {
	Data []domain.Order `json:"data"`
	Meta httpx.PageMeta `json:"meta"`
}
