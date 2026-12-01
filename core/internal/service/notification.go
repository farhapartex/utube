package service

import (
	"context"

	"github.com/farhapartex/utube/pkg/events"
)

type EventPublisher interface {
	Publish(ctx context.Context, topic, key, eventType string, payload any) (events.Envelope, error)
}

type NotificationService struct {
	publisher EventPublisher
}

func NewNotificationService(publisher EventPublisher) *NotificationService {
	return &NotificationService{publisher: publisher}
}

// SendTest publishes a test notification event to verify the pipeline end to end.
func (s *NotificationService) SendTest(ctx context.Context, message, requestedBy string) (events.Envelope, error) {
	return s.publisher.Publish(ctx, events.TopicNotifications, "", events.TypeNotificationTest, events.NotificationTestPayload{
		Message:     message,
		RequestedBy: requestedBy,
	})
}
