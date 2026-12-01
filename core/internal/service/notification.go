package service

import (
	"context"
	"strconv"
	"time"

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

// SendTestUserSignup publishes the event the real signup flow will emit, keyed by user so
// all events of one user stay ordered on one partition.
func (s *NotificationService) SendTestUserSignup(ctx context.Context, userID int64, name, email string) (events.Envelope, error) {
	return s.publisher.Publish(ctx, events.TopicNotifications, strconv.FormatInt(userID, 10), events.TypeUserSignup, events.UserSignupPayload{
		UserID:     userID,
		Name:       name,
		Email:      email,
		SignedUpAt: time.Now().UTC(),
	})
}
