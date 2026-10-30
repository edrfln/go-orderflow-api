// Package handler contains Gin HTTP handlers and request/response DTOs.
package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rosa/go-orderflow-api/internal/domain"
	"github.com/rosa/go-orderflow-api/internal/httpx"
	"github.com/rosa/go-orderflow-api/internal/middleware"
	"github.com/rosa/go-orderflow-api/internal/service"
)

// AuthHandler serves auth and profile endpoints.
type AuthHandler struct {
	svc *service.AuthService
}

// NewAuthHandler creates an AuthHandler.
func NewAuthHandler(svc *service.AuthService) *AuthHandler { return &AuthHandler{svc: svc} }

// RegisterRequest is the body of POST /auth/register.
type RegisterRequest struct {
	Email    string `json:"email" binding:"required,email,max=254"`
	Password string `json:"password" binding:"required,min=8,max=72"`
	Name     string `json:"name" binding:"required,min=1,max=100"`
}

// LoginRequest is the body of POST /auth/login.
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// TokenResponse is returned by login.
type TokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
}

// Register handles POST /auth/register.
//
//	@Summary	Register a customer account
//	@Tags		auth
//	@Accept	json
//	@Produce	json
//	@Param		body	body	RegisterRequest	true	"Request body"
//	@Success	201	{object} UserEnvelope
//	@Failure	400	{object}	httpx.ErrorBody
//	@Failure	409	{object}	httpx.ErrorBody
//	@Router		/auth/register [post]
func (h *AuthHandler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BindError(c, err)
		return
	}
	u, err := h.svc.Register(c.Request.Context(), req.Email, req.Password, req.Name)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Respond(c, http.StatusCreated, u)
}

// Login handles POST /auth/login.
//
//	@Summary	Log in and get a JWT access token
//	@Tags		auth
//	@Accept	json
//	@Produce	json
//	@Param		body	body	LoginRequest	true	"Request body"
//	@Success	200	{object} TokenEnvelope
//	@Failure	400	{object}	httpx.ErrorBody
//	@Failure	401	{object}	httpx.ErrorBody
//	@Router		/auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BindError(c, err)
		return
	}
	token, ttl, err := h.svc.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Respond(c, http.StatusOK, TokenResponse{AccessToken: token, TokenType: "Bearer", ExpiresIn: int(ttl.Seconds())})
}

// Me handles GET /me.
//
//	@Summary	Current user profile
//	@Tags		auth
//	@Produce	json
//	@Security	BearerAuth
//	@Success	200	{object} UserEnvelope
//	@Failure	401	{object}	httpx.ErrorBody
//	@Router		/me [get]
func (h *AuthHandler) Me(c *gin.Context) {
	cl, ok := middleware.ClaimsFrom(c)
	if !ok {
		httpx.Fail(c, domain.ErrUnauthorized)
		return
	}
	u, err := h.svc.GetProfile(c.Request.Context(), cl.UserID)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Respond(c, http.StatusOK, u)
}
