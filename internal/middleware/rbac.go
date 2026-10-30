package middleware

import (
	"slices"

	"github.com/gin-gonic/gin"
	"github.com/rosa/go-orderflow-api/internal/domain"
	"github.com/rosa/go-orderflow-api/internal/httpx"
)

// RequireRole allows only users holding one of the given roles. Must run after Auth.
func RequireRole(roles ...domain.Role) gin.HandlerFunc {
	return func(c *gin.Context) {
		cl, ok := ClaimsFrom(c)
		if !ok {
			httpx.Fail(c, domain.ErrUnauthorized)
			return
		}
		if !slices.Contains(roles, cl.Role) {
			httpx.Fail(c, domain.ErrForbidden)
			return
		}
		c.Next()
	}
}
