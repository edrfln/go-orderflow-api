package domain

import "errors"

// Domain errors. Handlers map these to HTTP status codes and error codes.
var (
	ErrNotFound           = errors.New("resource not found")
	ErrEmailTaken         = errors.New("email already registered")
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrUnauthorized       = errors.New("authentication required")
	ErrForbidden          = errors.New("insufficient permissions")
	ErrValidation         = errors.New("validation failed")
	ErrOutOfStock         = errors.New("insufficient stock")
	ErrInvalidTransition  = errors.New("invalid order status transition")
)
