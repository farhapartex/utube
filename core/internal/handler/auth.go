package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/farhapartex/utube/core/internal/domain"
	"github.com/farhapartex/utube/core/internal/service"
	"github.com/farhapartex/utube/pkg/httpserver"
)

type AuthUseCases interface {
	Signup(ctx context.Context, in service.SignupInput) (*domain.User, error)
	Activate(ctx context.Context, rawToken string) (service.ActivationResult, error)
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

type ActivateRequest struct {
	// raw tokens are 43 characters; the cap rejects junk before it reaches the database
	Token string `json:"token" binding:"required,max=128" example:"kX9fG2q7Lm0vR4sT8wY1zA3bC5dE6fH9jK2nP4qS7uV"`
}

const (
	signupSuccessMessage    = "Your account is created, check your email to activate it"
	activatedMessage        = "Your account is activated, you can now log in"
	alreadyActivatedMessage = "Your account is already activated, you can log in"
)

type AuthHandler struct {
	auth AuthUseCases
	log  *slog.Logger
}

func NewAuthHandler(auth AuthUseCases, log *slog.Logger) *AuthHandler {
	return &AuthHandler{auth: auth, log: log}
}

func (h *AuthHandler) Register(r gin.IRouter) {
	r.POST("/auth/signup", h.Signup)
	r.POST("/auth/activate", h.Activate)
}

// Signup godoc
//
//	@Summary		Register a new user
//	@Description	Creates an inactive account and queues a core.user_signup event; the notification service emails the activation link.
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		SignupRequest	true	"New user"
//	@Success		201		{object}	httpserver.Response[httpserver.MessageData]
//	@Failure		400		{object}	httpserver.ErrorResponse
//	@Failure		409		{object}	httpserver.ErrorResponse
//	@Failure		500		{object}	httpserver.ErrorResponse
//	@Router			/auth/signup [post]
func (h *AuthHandler) Signup(c *gin.Context) {
	var req SignupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpserver.RespondError(c, http.StatusBadRequest, err.Error())
		return
	}

	ctx := c.Request.Context()
	user, err := h.auth.Signup(ctx, service.SignupInput{Name: req.Name, Email: req.Email, Password: req.Password})
	switch {
	case errors.Is(err, domain.ErrEmailAlreadyExists):
		httpserver.RespondError(c, http.StatusConflict, err.Error())
		return
	case err != nil:
		h.log.ErrorContext(ctx, "signup failed", "error", err)
		httpserver.RespondError(c, http.StatusInternalServerError, "internal server error")
		return
	}

	h.log.InfoContext(ctx, "user signed up", "user_id", user.ID)
	httpserver.Respond(c, http.StatusCreated, httpserver.MessageData{Message: signupSuccessMessage})
}

// Activate godoc
//
//	@Summary		Activate an account
//	@Description	Consumes the token from the activation email. Repeating a used link succeeds without side effects.
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		ActivateRequest	true	"Token from the activation link"
//	@Success		200		{object}	httpserver.Response[httpserver.MessageData]
//	@Failure		400		{object}	httpserver.ErrorResponse
//	@Failure		500		{object}	httpserver.ErrorResponse
//	@Router			/auth/activate [post]
func (h *AuthHandler) Activate(c *gin.Context) {
	var req ActivateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpserver.RespondError(c, http.StatusBadRequest, err.Error())
		return
	}

	ctx := c.Request.Context()
	result, err := h.auth.Activate(ctx, strings.TrimSpace(req.Token))
	switch {
	case errors.Is(err, domain.ErrInvalidActivationToken), errors.Is(err, domain.ErrActivationTokenExpired):
		httpserver.RespondError(c, http.StatusBadRequest, err.Error())
		return
	case err != nil:
		h.log.ErrorContext(ctx, "activation failed", "error", err)
		httpserver.RespondError(c, http.StatusInternalServerError, "internal server error")
		return
	}

	message := activatedMessage
	if result == service.ActivationAlreadyDone {
		message = alreadyActivatedMessage
	}
	httpserver.Respond(c, http.StatusOK, httpserver.MessageData{Message: message})
}
