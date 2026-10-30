// Package middleware contains Gin middlewares.
package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/rosa/go-orderflow-api/internal/auth"
	"github.com/rosa/go-orderflow-api/internal/domain"
	"github.com/rosa/go-orderflow-api/internal/httpx"
)

const claimsKey = "auth.claims"

// Auth requires a valid Bearer token and stores its claims on the context.
func Auth(tokens *auth.TokenManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		h := c.GetHeader("Authorization")
		scheme, token, ok := strings.Cut(h, " ")
		if !ok || !strings.EqualFold(scheme, "Bearer") || token == "" {
			httpx.Fail(c, domain.ErrUnauthorized)
			return
		}
		claims, err := tokens.Parse(token)
		if err != nil {
			httpx.Fail(c, domain.ErrUnauthorized)
			return
		}
		c.Set(claimsKey, claims)
		c.Next()
	}
}

// ClaimsFrom returns the authenticated claims, if present.
func ClaimsFrom(c *gin.Context) (*auth.Claims, bool) {
	v, ok := c.Get(claimsKey)
	if !ok {
		return nil, false
	}
	cl, ok := v.(*auth.Claims)
	return cl, ok
}
