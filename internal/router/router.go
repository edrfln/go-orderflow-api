// Package router wires HTTP routes, middleware and handlers.
package router

import (
	"log/slog"

	"github.com/gin-gonic/gin"
	"github.com/rosa/go-orderflow-api/internal/auth"
	"github.com/rosa/go-orderflow-api/internal/domain"
	"github.com/rosa/go-orderflow-api/internal/handler"
	"github.com/rosa/go-orderflow-api/internal/middleware"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// Deps are the handlers and helpers the router needs.
type Deps struct {
	Logger   *slog.Logger
	Tokens   *auth.TokenManager
	Auth     *handler.AuthHandler
	Products *handler.ProductHandler
	Orders   *handler.OrderHandler
	Health   *handler.HealthHandler
}

// New builds the Gin engine.
func New(d Deps) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(middleware.Recovery(d.Logger), middleware.RequestLogger(d.Logger))

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	v1 := r.Group("/api/v1")
	v1.GET("/health", d.Health.Get)
	v1.POST("/auth/register", d.Auth.Register)
	v1.POST("/auth/login", d.Auth.Login)

	v1.GET("/products", d.Products.List)
	v1.GET("/products/:id", d.Products.Get)

	authed := v1.Group("", middleware.Auth(d.Tokens))
	authed.GET("/me", middleware.RequireRole(domain.RoleCustomer, domain.RoleAdmin), d.Auth.Me)

	customer := authed.Group("", middleware.RequireRole(domain.RoleCustomer))
	customer.POST("/orders", d.Orders.Place)
	customer.GET("/orders", d.Orders.ListMine)
	customer.GET("/orders/:id", d.Orders.Get)
	customer.POST("/orders/:id/cancel", d.Orders.Cancel)

	admin := authed.Group("", middleware.RequireRole(domain.RoleAdmin))
	admin.POST("/products", d.Products.Create)
	admin.PUT("/products/:id", d.Products.Update)
	admin.DELETE("/products/:id", d.Products.Delete)
	admin.GET("/admin/orders", d.Orders.AdminList)
	admin.PATCH("/admin/orders/:id/status", d.Orders.AdminUpdateStatus)
	return r
}
