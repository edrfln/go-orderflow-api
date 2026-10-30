package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/rosa/go-orderflow-api/internal/domain"
	"github.com/rosa/go-orderflow-api/internal/httpx"
	"github.com/rosa/go-orderflow-api/internal/service"
)

const (
	defaultLimit = 20
	maxLimit     = 100
)

// ProductHandler serves product endpoints.
type ProductHandler struct {
	svc *service.ProductService
}

// NewProductHandler creates a ProductHandler.
func NewProductHandler(svc *service.ProductService) *ProductHandler {
	return &ProductHandler{svc: svc}
}

// ProductRequest is the body of POST/PUT /products.
type ProductRequest struct {
	Name        string  `json:"name" binding:"required,max=200"`
	Description *string `json:"description" binding:"omitempty,max=2000"`
	Price       *int64  `json:"price" binding:"required,gte=0"`
	Stock       *int32  `json:"stock" binding:"required,gte=0"`
}

func (r ProductRequest) input() service.ProductInput {
	return service.ProductInput{Name: r.Name, Description: r.Description, Price: *r.Price, Stock: *r.Stock}
}

// ParsePage reads page/limit query params with defaults and bounds.
func ParsePage(c *gin.Context) (page, limit int) {
	page, _ = strconv.Atoi(c.Query("page"))
	limit, _ = strconv.Atoi(c.Query("limit"))
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = defaultLimit
	}
	if limit > maxLimit {
		limit = maxLimit
	}
	return page, limit
}

// List handles GET /products.
func (h *ProductHandler) List(c *gin.Context) {
	page, limit := ParsePage(c)
	items, total, err := h.svc.List(c.Request.Context(), domain.ProductFilter{
		Query: c.Query("q"), Sort: c.Query("sort"), Limit: limit, Offset: (page - 1) * limit,
	})
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.RespondPage(c, items, httpx.PageMeta{Page: page, Limit: limit, Total: total})
}

// Get handles GET /products/:id.
func (h *ProductHandler) Get(c *gin.Context) {
	id, ok := httpx.ParseID(c)
	if !ok {
		return
	}
	p, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Respond(c, http.StatusOK, p)
}

// Create handles POST /products.
func (h *ProductHandler) Create(c *gin.Context) {
	var req ProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BindError(c, err)
		return
	}
	p, err := h.svc.Create(c.Request.Context(), req.input())
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Respond(c, http.StatusCreated, p)
}

// Update handles PUT /products/:id.
func (h *ProductHandler) Update(c *gin.Context) {
	id, ok := httpx.ParseID(c)
	if !ok {
		return
	}
	var req ProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BindError(c, err)
		return
	}
	p, err := h.svc.Update(c.Request.Context(), id, req.input())
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Respond(c, http.StatusOK, p)
}

// Delete handles DELETE /products/:id.
func (h *ProductHandler) Delete(c *gin.Context) {
	id, ok := httpx.ParseID(c)
	if !ok {
		return
	}
	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		httpx.Fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
