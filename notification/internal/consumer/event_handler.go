package consumer

import (
	"context"
	"log/slog"

	"github.com/farhapartex/utube/pkg/events"
	"github.com/farhapartex/utube/pkg/kafka"
)

type UserEvents interface {
	OnSignup(ctx context.Context, eventID string, p events.UserSignupPayload) error
	OnActivated(ctx context.Context, eventID string, p events.UserActivatedPayload) error
}

type eventFunc func(ctx context.Context, e events.Envelope, log *slog.Logger) error

// EventHandler consumes domain events and routes each type to the service that handles it.
type EventHandler struct {
	routes map[string]eventFunc
	log    *slog.Logger
}

func NewEventHandler(users UserEvents, log *slog.Logger) *EventHandler {
	h := &EventHandler{log: log}
	h.routes = map[string]eventFunc{
		events.TypeNotificationTest: handleTest,
		events.TypeUserSignup:       handleUserSignup(users),
		events.TypeUserActivated:    handleUserActivated(users),
	}
	return h
}

// Handle decodes the envelope and dispatches it; unknown types are skipped so new publishers can
// roll out before this service learns about them.
func (h *EventHandler) Handle(ctx context.Context, msg kafka.Message) error {
	envelope, err := events.Decode(msg.Value)
	if err != nil {
		return err
	}

	log := h.log.With(
		"event_id", envelope.ID,
		"event_type", envelope.Type,
		"source", envelope.Source,
		"topic", msg.Topic,
		"partition", msg.Partition,
		"offset", msg.Offset,
	)

	route, ok := h.routes[envelope.Type]
	if !ok {
		log.WarnContext(ctx, "skipping unhandled event type")
		return nil
	}
	return route(ctx, envelope, log)
}

func handleTest(ctx context.Context, e events.Envelope, log *slog.Logger) error {
	payload, err := events.DecodePayload[events.NotificationTestPayload](e)
	if err != nil {
		return err
	}
	log.InfoContext(ctx, "notification event received",
		"message", payload.Message,
		"requested_by", payload.RequestedBy,
		"occurred_at", e.OccurredAt,
	)
	return nil
}

func handleUserSignup(users UserEvents) eventFunc {
	return func(ctx context.Context, e events.Envelope, log *slog.Logger) error {
		payload, err := events.DecodePayload[events.UserSignupPayload](e)
		if err != nil {
			return err
		}
		if err := users.OnSignup(ctx, e.ID, payload); err != nil {
			return err
		}
		log.InfoContext(ctx, "verify email queued", "user_id", payload.UserID)
		return nil
	}
}

func handleUserActivated(users UserEvents) eventFunc {
	return func(ctx context.Context, e events.Envelope, log *slog.Logger) error {
		payload, err := events.DecodePayload[events.UserActivatedPayload](e)
		if err != nil {
			return err
		}
		if err := users.OnActivated(ctx, e.ID, payload); err != nil {
			return err
		}
		log.InfoContext(ctx, "onboarding email queued", "user_id", payload.UserID)
		return nil
	}
}
