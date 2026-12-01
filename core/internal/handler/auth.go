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
	"github.com/farhapartex/utube/pkg/auth"
	"github.com/farhapartex/utube/pkg/httpserver"
)

type AuthUseCases interface {
	Signup(ctx context.Context, in service.SignupInput) (*domain.User, error)
	Activate(ctx context.Context, rawToken string) (service.ActivationResult, error)
}

type SessionUseCases interface {
	Login(ctx context.Context, email, password string, client service.ClientInfo) (service.TokenPair, error)
	Refresh(ctx context.Context, rawRefreshToken string) (service.TokenPair, error)
	Logout(ctx context.Context, userID, sessionID int64) error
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

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email,max=255" example:"jane@example.com"`
	Password string `json:"password" binding:"required,max=128" example:"s3cret-password"`
}

// UnmarshalJSON trims the email before validation; the password is used exactly as sent.
func (r *LoginRequest) UnmarshalJSON(data []byte) error {
	type raw LoginRequest
	var v raw
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	v.Email = strings.TrimSpace(v.Email)
	*r = LoginRequest(v)
	return nil
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required,max=128" example:"Qm9yZWQ_dG9rZW4tZXhhbXBsZS1mb3ItZG9jcw"`
}

// TokenResponse follows the OAuth 2.0 token response field names, which clients already understand.
type TokenResponse struct {
	AccessToken      string `json:"access_token" example:"eyJhbGciOiJFZERTQSIsImtpZCI6Ii4uLiIsInR5cCI6IkpXVCJ9..."`
	TokenType        string `json:"token_type" example:"Bearer"`
	ExpiresIn        int64  `json:"expires_in" example:"900"`
	RefreshToken     string `json:"refresh_token" example:"Qm9yZWQ_dG9rZW4tZXhhbXBsZS1mb3ItZG9jcw"`
	RefreshExpiresIn int64  `json:"refresh_expires_in" example:"2592000"`
}

const tokenTypeBearer = "Bearer"

const (
	signupSuccessMessage    = "Your account is created, check your email to activate it"
	activatedMessage        = "Your account is activated, you can now log in"
	alreadyActivatedMessage = "Your account is already activated, you can log in"
	loggedOutMessage        = "You have been logged out"
)

// AuthLimits holds the rate limit middleware for each auth route; nil means unlimited.
type AuthLimits struct {
	Signup   gin.HandlerFunc
	Activate gin.HandlerFunc
	Login    gin.HandlerFunc
	Refresh  gin.HandlerFunc
	Logout   gin.HandlerFunc
}

type AuthHandler struct {
	auth        AuthUseCases
	sessions    SessionUseCases
	limits      AuthLimits
	requireAuth gin.HandlerFunc
	log         *slog.Logger
	now         func() time.Time
}

// NewAuthHandler takes requireAuth for routes that need a logged in user, normally auth.Required.
func NewAuthHandler(authUC AuthUseCases, sessions SessionUseCases, limits AuthLimits, requireAuth gin.HandlerFunc, log *slog.Logger) *AuthHandler {
	return &AuthHandler{auth: authUC, sessions: sessions, limits: limits, requireAuth: requireAuth, log: log, now: time.Now}
}

func (h *AuthHandler) Register(r gin.IRouter) {
	r.POST("/auth/signup", withLimit(h.limits.Signup, h.Signup)...)
	r.POST("/auth/activate", withLimit(h.limits.Activate, h.Activate)...)
	r.POST("/auth/login", withLimit(h.limits.Login, h.Login)...)
	r.POST("/auth/refresh", withLimit(h.limits.Refresh, h.Refresh)...)
	r.POST("/auth/logout", withLimit(h.limits.Logout, h.requireAuth, h.Logout)...)
}

func withLimit(limit gin.HandlerFunc, handlers ...gin.HandlerFunc) []gin.HandlerFunc {
	if limit == nil {
		return handlers
	}
	return append([]gin.HandlerFunc{limit}, handlers...)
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
//	@Failure		429		{object}	httpserver.ErrorResponse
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
//	@Failure		429		{object}	httpserver.ErrorResponse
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

// Login godoc
//
//	@Summary		Log in
//	@Description	Returns a short-lived access token and a single-use refresh token.
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		LoginRequest	true	"Credentials"
//	@Success		200		{object}	httpserver.Response[TokenResponse]
//	@Failure		400		{object}	httpserver.ErrorResponse
//	@Failure		401		{object}	httpserver.ErrorResponse
//	@Failure		403		{object}	httpserver.ErrorResponse
//	@Failure		429		{object}	httpserver.ErrorResponse
//	@Failure		500		{object}	httpserver.ErrorResponse
//	@Router			/auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpserver.RespondError(c, http.StatusBadRequest, err.Error())
		return
	}

	ctx := c.Request.Context()
	client := service.ClientInfo{UserAgent: c.Request.UserAgent(), IPAddress: c.ClientIP()}

	pair, err := h.sessions.Login(ctx, req.Email, req.Password, client)
	switch {
	case errors.Is(err, domain.ErrInvalidCredentials):
		httpserver.RespondError(c, http.StatusUnauthorized, err.Error())
		return
	case errors.Is(err, domain.ErrAccountNotActivated):
		httpserver.RespondError(c, http.StatusForbidden, err.Error())
		return
	case err != nil:
		h.log.ErrorContext(ctx, "login failed", "error", err)
		httpserver.RespondError(c, http.StatusInternalServerError, "internal server error")
		return
	}

	httpserver.Respond(c, http.StatusOK, h.tokenResponse(pair))
}

// Refresh godoc
//
//	@Summary		Refresh tokens
//	@Description	Exchanges a refresh token for a new token pair. Each refresh token works once; reusing one revokes the session.
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		RefreshRequest	true	"Refresh token from login or the previous refresh"
//	@Success		200		{object}	httpserver.Response[TokenResponse]
//	@Failure		400		{object}	httpserver.ErrorResponse
//	@Failure		401		{object}	httpserver.ErrorResponse
//	@Failure		429		{object}	httpserver.ErrorResponse
//	@Failure		500		{object}	httpserver.ErrorResponse
//	@Router			/auth/refresh [post]
func (h *AuthHandler) Refresh(c *gin.Context) {
	var req RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpserver.RespondError(c, http.StatusBadRequest, err.Error())
		return
	}

	ctx := c.Request.Context()
	pair, err := h.sessions.Refresh(ctx, strings.TrimSpace(req.RefreshToken))
	switch {
	case errors.Is(err, domain.ErrRefreshTokenReused):
		h.log.WarnContext(ctx, "refresh token reuse detected, session revoked", "ip", c.ClientIP())
		httpserver.RespondError(c, http.StatusUnauthorized, domain.ErrInvalidRefreshToken.Error())
		return
	case errors.Is(err, domain.ErrInvalidRefreshToken):
		httpserver.RespondError(c, http.StatusUnauthorized, err.Error())
		return
	case err != nil:
		h.log.ErrorContext(ctx, "token refresh failed", "error", err)
		httpserver.RespondError(c, http.StatusInternalServerError, "internal server error")
		return
	}

	httpserver.Respond(c, http.StatusOK, h.tokenResponse(pair))
}

// Logout godoc
//
//	@Summary		Log out
//	@Description	Revokes the session of the access token, including its refresh tokens, and publishes core.session_revoked so other services reject its access tokens. Repeating it succeeds.
//	@Tags			auth
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{object}	httpserver.Response[httpserver.MessageData]
//	@Failure		401	{object}	httpserver.ErrorResponse
//	@Failure		429	{object}	httpserver.ErrorResponse
//	@Failure		500	{object}	httpserver.ErrorResponse
//	@Router			/auth/logout [post]
func (h *AuthHandler) Logout(c *gin.Context) {
	ctx := c.Request.Context()
	p, ok := auth.PrincipalFrom(ctx)
	if !ok {
		httpserver.RespondError(c, http.StatusUnauthorized, "authentication required")
		return
	}

	if err := h.sessions.Logout(ctx, p.UserID, p.SessionID); err != nil {
		h.log.ErrorContext(ctx, "logout failed", "error", err, "session_id", p.SessionID)
		httpserver.RespondError(c, http.StatusInternalServerError, "internal server error")
		return
	}

	h.log.InfoContext(ctx, "user logged out", "user_id", p.UserID, "session_id", p.SessionID)
	httpserver.Respond(c, http.StatusOK, httpserver.MessageData{Message: loggedOutMessage})
}

func (h *AuthHandler) tokenResponse(p service.TokenPair) TokenResponse {
	now := h.now()
	return TokenResponse{
		AccessToken:      p.AccessToken,
		TokenType:        tokenTypeBearer,
		ExpiresIn:        int64(p.AccessExpiresAt.Sub(now).Round(time.Second).Seconds()),
		RefreshToken:     p.RefreshToken,
		RefreshExpiresIn: int64(p.RefreshExpiresAt.Sub(now).Round(time.Second).Seconds()),
	}
}
