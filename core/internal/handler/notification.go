package handler

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/farhapartex/utube/pkg/events"
	"github.com/farhapartex/utube/pkg/httpserver"
)

const defaultTestMessage = "hello from core"

type NotificationSender interface {
	SendTest(ctx context.Context, message, requestedBy string) (events.Envelope, error)
}

type PublishedEventResponse struct {
	EventID string `json:"event_id" example:"019ad9c4-6a7e-7c3b-9d2e-1f0a5b6c7d8e"`
	Type    string `json:"type" example:"notification.test"`
	Topic   string `json:"topic" example:"notification.events"`
}

type NotificationHandler struct {
	sender NotificationSender
	log    *slog.Logger
}

func NewNotificationHandler(sender NotificationSender, log *slog.Logger) *NotificationHandler {
	return &NotificationHandler{sender: sender, log: log}
}

func (h *NotificationHandler) Register(r gin.IRouter) {
	r.GET("/notifications/test", h.SendTest)
}

// SendTest godoc
//
//	@Summary		Publish a test notification event
//	@Description	Publishes a notification.test event to Kafka; the notification service consumes and logs it.
//	@Tags			notifications
//	@Produce		json
//	@Param			message	query		string	false	"Message carried in the event payload"
//	@Success		202		{object}	httpserver.Response[PublishedEventResponse]
//	@Failure		503		{object}	httpserver.ErrorResponse
//	@Router			/notifications/test [get]
func (h *NotificationHandler) SendTest(c *gin.Context) {
	message := c.DefaultQuery("message", defaultTestMessage)

	envelope, err := h.sender.SendTest(c.Request.Context(), message, c.ClientIP())
	h.respondPublished(c, envelope, err)
}

func (h *NotificationHandler) respondPublished(c *gin.Context, envelope events.Envelope, err error) {
	ctx := c.Request.Context()
	if err != nil {
		h.log.ErrorContext(ctx, "failed to publish event", "error", err)
		httpserver.RespondError(c, http.StatusServiceUnavailable, "failed to publish event")
		return
	}

	h.log.InfoContext(ctx, "event published", "event_id", envelope.ID, "type", envelope.Type)
	httpserver.Respond(c, http.StatusAccepted, PublishedEventResponse{
		EventID: envelope.ID,
		Type:    envelope.Type,
		Topic:   events.TopicNotifications,
	})
}
