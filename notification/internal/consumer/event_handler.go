package consumer

import (
	"context"
	"log/slog"

	"github.com/farhapartex/utube/pkg/events"
	"github.com/farhapartex/utube/pkg/kafka"
)

type EventHandler struct {
	log *slog.Logger
}

func NewEventHandler(log *slog.Logger) *EventHandler {
	return &EventHandler{log: log}
}

// Handle decodes the envelope and dispatches by event type; unknown types are skipped so new
// publishers can roll out before this service learns about them.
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

	switch envelope.Type {
	case events.TypeNotificationTest:
		payload, err := events.DecodePayload[events.NotificationTestPayload](envelope)
		if err != nil {
			return err
		}
		log.InfoContext(ctx, "notification event received",
			"message", payload.Message,
			"requested_by", payload.RequestedBy,
			"occurred_at", envelope.OccurredAt,
		)
	default:
		log.WarnContext(ctx, "skipping unhandled event type")
	}

	return nil
}
