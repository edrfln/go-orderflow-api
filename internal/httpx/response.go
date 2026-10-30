// Package httpx holds shared HTTP response helpers (uniform success/error envelopes).
package httpx

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/rosa/go-orderflow-api/internal/domain"
)

// ErrorBody is the uniform error envelope.
type ErrorBody struct {
	Error ErrorDetail `json:"error"`
}

// ErrorDetail describes an error.
type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Respond writes {"data": ...} with the given status.
func Respond(c *gin.Context, status int, data any) {
	c.JSON(status, gin.H{"data": data})
}

// Fail maps an error to the uniform error response.
func Fail(c *gin.Context, err error) {
	status, code, msg := http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error"
	var verrs validator.ValidationErrors
	switch {
	case errors.As(err, &verrs):
		status, code, msg = http.StatusBadRequest, "VALIDATION_ERROR", "invalid field: "+verrs[0].Field()
	case errors.Is(err, domain.ErrValidation):
		status, code, msg = http.StatusBadRequest, "VALIDATION_ERROR", err.Error()
	case errors.Is(err, domain.ErrNotFound):
		status, code, msg = http.StatusNotFound, "NOT_FOUND", err.Error()
	case errors.Is(err, domain.ErrEmailTaken):
		status, code, msg = http.StatusConflict, "EMAIL_TAKEN", err.Error()
	case errors.Is(err, domain.ErrInvalidCredentials):
		status, code, msg = http.StatusUnauthorized, "INVALID_CREDENTIALS", err.Error()
	case errors.Is(err, domain.ErrUnauthorized):
		status, code, msg = http.StatusUnauthorized, "UNAUTHORIZED", "authentication required"
	case errors.Is(err, domain.ErrForbidden):
		status, code, msg = http.StatusForbidden, "FORBIDDEN", err.Error()
	case errors.Is(err, domain.ErrOutOfStock):
		status, code, msg = http.StatusConflict, "OUT_OF_STOCK", err.Error()
	case errors.Is(err, domain.ErrInvalidTransition):
		status, code, msg = http.StatusConflict, "INVALID_STATUS_TRANSITION", err.Error()
	default:
		slog.Error("unhandled error", "error", err, "path", c.FullPath())
	}
	c.AbortWithStatusJSON(status, ErrorBody{Error: ErrorDetail{Code: code, Message: msg}})
}

// BindError reports a malformed or invalid request body.
func BindError(c *gin.Context, err error) {
	var verrs validator.ValidationErrors
	if errors.As(err, &verrs) {
		Fail(c, err)
		return
	}
	c.AbortWithStatusJSON(http.StatusBadRequest, ErrorBody{Error: ErrorDetail{Code: "BAD_REQUEST", Message: "malformed request body"}})
}

// PageMeta describes a paginated result.
type PageMeta struct {
	Page  int   `json:"page"`
	Limit int   `json:"limit"`
	Total int64 `json:"total"`
}

// RespondPage writes {"data": [...], "meta": {...}}.
func RespondPage(c *gin.Context, data any, meta PageMeta) {
	c.JSON(http.StatusOK, gin.H{"data": data, "meta": meta})
}

// ParseID reads the :id path parameter; on failure it writes a 400 and returns false.
func ParseID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		Fail(c, fmt.Errorf("%w: invalid id", domain.ErrValidation))
		return 0, false
	}
	return id, true
}
