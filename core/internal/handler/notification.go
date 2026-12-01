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
	SendTestUserSignup(ctx context.Context, userID int64, name, email string) (events.Envelope, error)
}

type PublishedEventResponse struct {
	EventID string `json:"event_id" example:"019ad9c4-6a7e-7c3b-9d2e-1f0a5b6c7d8e"`
	Type    string `json:"type" example:"notification.test"`
	Topic   string `json:"topic" example:"notification.events"`
}

type TestUserSignupRequest struct {
	UserID int64  `json:"user_id" binding:"required,gt=0" example:"42"`
	Name   string `json:"name" binding:"required,max=100" example:"Jane Doe"`
	Email  string `json:"email" binding:"required,email,max=255" example:"jane@example.com"`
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
	r.POST("/notifications/test/user-signup", h.SendTestUserSignup)
}

// SendTest godoc
//
//	@Summary		Publish a test notification event
//	@Description	Publishes a notification.test event to Kafka; the notification service consumes and logs it.
//	@Tags			notifications
//	@Produce		json
//	@Param			message	query		string	false	"Message carried in the event payload"
//	@Success		202		{object}	PublishedEventResponse
//	@Failure		503		{object}	httpserver.ErrorResponse
//	@Router			/notifications/test [get]
func (h *NotificationHandler) SendTest(c *gin.Context) {
	message := c.DefaultQuery("message", defaultTestMessage)

	envelope, err := h.sender.SendTest(c.Request.Context(), message, c.ClientIP())
	h.respondPublished(c, envelope, err)
}

// SendTestUserSignup godoc
//
//	@Summary		Publish a test user signup event
//	@Description	Publishes a core.user_signup event; the notification service sends the account registered email.
//	@Tags			notifications
//	@Accept			json
//	@Produce		json
//	@Param			request	body		TestUserSignupRequest	true	"Simulated new user"
//	@Success		202		{object}	PublishedEventResponse
//	@Failure		400		{object}	httpserver.ErrorResponse
//	@Failure		503		{object}	httpserver.ErrorResponse
//	@Router			/notifications/test/user-signup [post]
func (h *NotificationHandler) SendTestUserSignup(c *gin.Context) {
	var req TestUserSignupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, httpserver.ErrorResponse{Error: err.Error()})
		return
	}

	envelope, err := h.sender.SendTestUserSignup(c.Request.Context(), req.UserID, req.Name, req.Email)
	h.respondPublished(c, envelope, err)
}

func (h *NotificationHandler) respondPublished(c *gin.Context, envelope events.Envelope, err error) {
	ctx := c.Request.Context()
	if err != nil {
		h.log.ErrorContext(ctx, "failed to publish event", "error", err)
		c.JSON(http.StatusServiceUnavailable, httpserver.ErrorResponse{Error: "failed to publish event"})
		return
	}

	h.log.InfoContext(ctx, "event published", "event_id", envelope.ID, "type", envelope.Type)
	c.JSON(http.StatusAccepted, PublishedEventResponse{
		EventID: envelope.ID,
		Type:    envelope.Type,
		Topic:   events.TopicNotifications,
	})
}
