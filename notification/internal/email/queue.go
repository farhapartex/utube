package email

import (
	"context"

	"github.com/farhapartex/utube/pkg/events"
)

type Publisher interface {
	Publish(ctx context.Context, topic, key, eventType string, payload any) (events.Envelope, error)
}

// Queue puts rendered emails on the send topic, keyed by recipient so one person's emails stay in order.
type Queue struct {
	publisher Publisher
}

func NewQueue(publisher Publisher) *Queue {
	return &Queue{publisher: publisher}
}

func (q *Queue) Enqueue(ctx context.Context, msg Message) error {
	_, err := q.publisher.Publish(ctx, TopicSend, msg.ToAddress, TypeSend, msg)
	return err
}
