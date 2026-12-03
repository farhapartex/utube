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

	"github.com/farhapartex/utube/pkg/auth"
	"github.com/farhapartex/utube/pkg/httpserver"
	"github.com/farhapartex/utube/video/internal/domain"
	"github.com/farhapartex/utube/video/internal/service"
)

type ChannelUseCases interface {
	Create(ctx context.Context, ownerUserID int64, in service.CreateChannelInput) (*domain.Channel, error)
}

type CreateChannelRequest struct {
	Handle      string `json:"handle" binding:"required,max=31"`
	Name        string `json:"name" binding:"required,max=100"`
	Description string `json:"description" binding:"max=5000"`
}

// UnmarshalJSON trims fields before validation, so a name of only spaces is rejected as missing.
func (r *CreateChannelRequest) UnmarshalJSON(data []byte) error {
	type raw CreateChannelRequest
	var v raw
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	v.Handle = strings.TrimSpace(v.Handle)
	v.Name = strings.TrimSpace(v.Name)
	v.Description = strings.TrimSpace(v.Description)
	*r = CreateChannelRequest(v)
	return nil
}

type ChannelResponse struct {
	ID          int64     `json:"id"`
	Handle      string    `json:"handle"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}

type ChannelHandler struct {
	channels    ChannelUseCases
	requireAuth gin.HandlerFunc
	log         *slog.Logger
}

func NewChannelHandler(channels ChannelUseCases, requireAuth gin.HandlerFunc, log *slog.Logger) *ChannelHandler {
	return &ChannelHandler{channels: channels, requireAuth: requireAuth, log: log}
}

func (h *ChannelHandler) Register(r gin.IRouter) {
	r.POST("/channels", h.requireAuth, h.Create)
}

// Create makes a channel owned by the caller. The owner comes from the access token, never the body.
func (h *ChannelHandler) Create(c *gin.Context) {
	ctx := c.Request.Context()
	p, ok := auth.PrincipalFrom(ctx)
	if !ok {
		httpserver.RespondError(c, http.StatusUnauthorized, "authentication required")
		return
	}

	var req CreateChannelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpserver.RespondError(c, http.StatusBadRequest, err.Error())
		return
	}

	channel, err := h.channels.Create(ctx, p.UserID, service.CreateChannelInput{
		Handle:      req.Handle,
		Name:        req.Name,
		Description: req.Description,
	})
	switch {
	case errors.Is(err, domain.ErrInvalidHandle):
		httpserver.RespondError(c, http.StatusBadRequest, err.Error())
		return
	case errors.Is(err, domain.ErrHandleTaken), errors.Is(err, domain.ErrChannelExists):
		httpserver.RespondError(c, http.StatusConflict, err.Error())
		return
	case err != nil:
		h.log.ErrorContext(ctx, "create channel failed", "error", err, "user_id", p.UserID)
		httpserver.RespondError(c, http.StatusInternalServerError, "internal server error")
		return
	}

	h.log.InfoContext(ctx, "channel created", "channel_id", channel.ID, "user_id", p.UserID)
	httpserver.Respond(c, http.StatusCreated, ChannelResponse{
		ID:          channel.ID,
		Handle:      channel.Handle,
		Name:        channel.Name,
		Description: channel.Description,
		CreatedAt:   channel.CreatedAt,
	})
}
