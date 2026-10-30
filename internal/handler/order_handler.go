package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rosa/go-orderflow-api/internal/domain"
	"github.com/rosa/go-orderflow-api/internal/httpx"
	"github.com/rosa/go-orderflow-api/internal/middleware"
	"github.com/rosa/go-orderflow-api/internal/service"
)

// OrderHandler serves customer and admin order endpoints.
type OrderHandler struct {
	svc *service.OrderService
}

// NewOrderHandler creates an OrderHandler.
func NewOrderHandler(svc *service.OrderService) *OrderHandler { return &OrderHandler{svc: svc} }

// PlaceOrderRequest is the body of POST /orders.
type PlaceOrderRequest struct {
	Items []struct {
		ProductID int64 `json:"product_id" binding:"required,gt=0"`
		Quantity  int32 `json:"quantity" binding:"required,gt=0"`
	} `json:"items" binding:"required,min=1,max=50,dive"`
}

// UpdateStatusRequest is the body of PATCH /admin/orders/:id/status.
type UpdateStatusRequest struct {
	Status string `json:"status" binding:"required,oneof=pending paid shipped completed cancelled"`
}

func userID(c *gin.Context) (int64, bool) {
	cl, ok := middleware.ClaimsFrom(c)
	if !ok {
		httpx.Fail(c, domain.ErrUnauthorized)
		return 0, false
	}
	return cl.UserID, true
}

// Place handles POST /orders.
//
//	@Summary	Place an order
//	@Tags		orders
//	@Description	Checks and reduces stock in one transaction and snapshots prices. Returns 409 OUT_OF_STOCK if any item lacks stock.
//	@Accept	json
//	@Produce	json
//	@Security	BearerAuth
//	@Param		body	body	PlaceOrderRequest	true	"Request body"
//	@Success	201	{object} OrderEnvelope
//	@Failure	400	{object}	httpx.ErrorBody
//	@Failure	401	{object}	httpx.ErrorBody
//	@Failure	403	{object}	httpx.ErrorBody
//	@Failure	404	{object}	httpx.ErrorBody
//	@Failure	409	{object}	httpx.ErrorBody
//	@Router		/orders [post]
func (h *OrderHandler) Place(c *gin.Context) {
	uid, ok := userID(c)
	if !ok {
		return
	}
	var req PlaceOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BindError(c, err)
		return
	}
	in := make([]service.OrderItemInput, 0, len(req.Items))
	for _, it := range req.Items {
		in = append(in, service.OrderItemInput{ProductID: it.ProductID, Quantity: it.Quantity})
	}
	o, err := h.svc.PlaceOrder(c.Request.Context(), uid, in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Respond(c, http.StatusCreated, o)
}

// ListMine handles GET /orders.
//
//	@Summary	List my orders
//	@Tags		orders
//	@Produce	json
//	@Security	BearerAuth
//	@Param		page	query	int	false	"Page number (default 1)"
//	@Param		limit	query	int	false	"Page size (default 20, max 100)"
//	@Success	200	{object} OrderListEnvelope
//	@Failure	401	{object}	httpx.ErrorBody
//	@Failure	403	{object}	httpx.ErrorBody
//	@Router		/orders [get]
func (h *OrderHandler) ListMine(c *gin.Context) {
	uid, ok := userID(c)
	if !ok {
		return
	}
	page, limit := ParsePage(c)
	items, total, err := h.svc.ListMine(c.Request.Context(), uid, limit, (page-1)*limit)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.RespondPage(c, items, httpx.PageMeta{Page: page, Limit: limit, Total: total})
}

// Get handles GET /orders/:id.
//
//	@Summary	Get my order with items and events
//	@Tags		orders
//	@Produce	json
//	@Security	BearerAuth
//	@Param		id	path	int	true	"ID"
//	@Success	200	{object} OrderEnvelope
//	@Failure	400	{object}	httpx.ErrorBody
//	@Failure	401	{object}	httpx.ErrorBody
//	@Failure	403	{object}	httpx.ErrorBody
//	@Failure	404	{object}	httpx.ErrorBody
//	@Router		/orders/{id} [get]
func (h *OrderHandler) Get(c *gin.Context) {
	uid, ok := userID(c)
	if !ok {
		return
	}
	id, ok := httpx.ParseID(c)
	if !ok {
		return
	}
	o, err := h.svc.Get(c.Request.Context(), uid, id)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Respond(c, http.StatusOK, o)
}

// Cancel handles POST /orders/:id/cancel.
//
//	@Summary	Cancel my pending order
//	@Tags		orders
//	@Description	Only pending orders can be cancelled. Stock is restored.
//	@Produce	json
//	@Security	BearerAuth
//	@Param		id	path	int	true	"ID"
//	@Success	200	{object} OrderEnvelope
//	@Failure	400	{object}	httpx.ErrorBody
//	@Failure	401	{object}	httpx.ErrorBody
//	@Failure	403	{object}	httpx.ErrorBody
//	@Failure	404	{object}	httpx.ErrorBody
//	@Failure	409	{object}	httpx.ErrorBody
//	@Router		/orders/{id}/cancel [post]
func (h *OrderHandler) Cancel(c *gin.Context) {
	uid, ok := userID(c)
	if !ok {
		return
	}
	id, ok := httpx.ParseID(c)
	if !ok {
		return
	}
	o, err := h.svc.Cancel(c.Request.Context(), uid, id)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Respond(c, http.StatusOK, o)
}

// AdminList handles GET /admin/orders.
//
//	@Summary	List all orders (admin)
//	@Tags		admin
//	@Produce	json
//	@Security	BearerAuth
//	@Param		page	query	int	false	"Page number (default 1)"
//	@Param		limit	query	int	false	"Page size (default 20, max 100)"
//	@Param		status	query	string	false	"Filter: pending, paid, shipped, completed, cancelled"
//	@Success	200	{object} OrderListEnvelope
//	@Failure	400	{object}	httpx.ErrorBody
//	@Failure	401	{object}	httpx.ErrorBody
//	@Failure	403	{object}	httpx.ErrorBody
//	@Router		/admin/orders [get]
func (h *OrderHandler) AdminList(c *gin.Context) {
	page, limit := ParsePage(c)
	items, total, err := h.svc.ListAll(c.Request.Context(), c.Query("status"), limit, (page-1)*limit)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.RespondPage(c, items, httpx.PageMeta{Page: page, Limit: limit, Total: total})
}

// AdminUpdateStatus handles PATCH /admin/orders/:id/status.
//
//	@Summary	Change an order's status (admin)
//	@Tags		admin
//	@Description	Allowed: pending→paid|cancelled, paid→shipped|cancelled, shipped→completed. Cancelling restores stock.
//	@Accept	json
//	@Produce	json
//	@Security	BearerAuth
//	@Param		body	body	UpdateStatusRequest	true	"Request body"
//	@Param		id	path	int	true	"ID"
//	@Success	200	{object} OrderEnvelope
//	@Failure	400	{object}	httpx.ErrorBody
//	@Failure	401	{object}	httpx.ErrorBody
//	@Failure	403	{object}	httpx.ErrorBody
//	@Failure	404	{object}	httpx.ErrorBody
//	@Failure	409	{object}	httpx.ErrorBody
//	@Router		/admin/orders/{id}/status [patch]
func (h *OrderHandler) AdminUpdateStatus(c *gin.Context) {
	id, ok := httpx.ParseID(c)
	if !ok {
		return
	}
	var req UpdateStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BindError(c, err)
		return
	}
	o, err := h.svc.UpdateStatus(c.Request.Context(), id, domain.OrderStatus(req.Status))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Respond(c, http.StatusOK, o)
}
