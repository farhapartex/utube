package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/farhapartex/utube/core/internal/domain"
	"github.com/farhapartex/utube/core/internal/service"
	"github.com/farhapartex/utube/pkg/httpserver"
)

type Signupper interface {
	Signup(ctx context.Context, in service.SignupInput) (*domain.User, error)
}

type SignupRequest struct {
	Name  string `json:"name" binding:"required,max=100" example:"Jane Doe"`
	Email string `json:"email" binding:"required,email,max=255" example:"jane@example.com"`
	// argon2id has no input limit, the cap only stops oversized payloads from wasting CPU
	Password string `json:"password" binding:"required,min=8,max=128" example:"s3cret-password"`
}

// UnmarshalJSON trims name and email before validation runs, so "  jane@example.com " is accepted.
// The password is left untouched because surrounding spaces may be part of it.
func (r *SignupRequest) UnmarshalJSON(data []byte) error {
	type raw SignupRequest
	var v raw
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	v.Name = strings.TrimSpace(v.Name)
	v.Email = strings.TrimSpace(v.Email)
	*r = SignupRequest(v)
	return nil
}

type UserResponse struct {
	ID          int64      `json:"id" example:"42"`
	Name        string     `json:"name" example:"Jane Doe"`
	Email       string     `json:"email" example:"jane@example.com"`
	JoinedAt    time.Time  `json:"joined_at" example:"2026-12-01T10:00:00Z"`
	IsActive    bool       `json:"is_active" example:"false"`
	ActivatedAt *time.Time `json:"activated_at" example:"2026-12-02T09:30:00Z"`
}

type AuthHandler struct {
	auth Signupper
	log  *slog.Logger
}

func NewAuthHandler(auth Signupper, log *slog.Logger) *AuthHandler {
	return &AuthHandler{auth: auth, log: log}
}

func (h *AuthHandler) Register(r gin.IRouter) {
	r.POST("/auth/signup", h.Signup)
}

// Signup godoc
//
//	@Summary		Register a new user
//	@Description	Creates the account and queues a core.user_signup event; the notification service sends the welcome email.
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		SignupRequest	true	"New user"
//	@Success		201		{object}	UserResponse
//	@Failure		400		{object}	httpserver.ErrorResponse
//	@Failure		409		{object}	httpserver.ErrorResponse
//	@Failure		500		{object}	httpserver.ErrorResponse
//	@Router			/auth/signup [post]
func (h *AuthHandler) Signup(c *gin.Context) {
	var req SignupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, httpserver.ErrorResponse{Error: err.Error()})
		return
	}

	ctx := c.Request.Context()
	user, err := h.auth.Signup(ctx, service.SignupInput{Name: req.Name, Email: req.Email, Password: req.Password})
	switch {
	case errors.Is(err, domain.ErrEmailAlreadyExists):
		c.JSON(http.StatusConflict, httpserver.ErrorResponse{Error: err.Error()})
		return
	case err != nil:
		h.log.ErrorContext(ctx, "signup failed", "error", err)
		c.JSON(http.StatusInternalServerError, httpserver.ErrorResponse{Error: "internal server error"})
		return
	}

	h.log.InfoContext(ctx, "user signed up", "user_id", user.ID)
	c.JSON(http.StatusCreated, UserResponse{
		ID:          user.ID,
		Name:        user.Name,
		Email:       user.Email,
		JoinedAt:    user.JoinedAt,
		IsActive:    user.IsActive,
		ActivatedAt: user.ActivatedAt,
	})
}
