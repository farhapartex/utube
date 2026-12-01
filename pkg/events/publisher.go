package events

import (
	"context"
	"encoding/json"
	"fmt"
)

// RecordProducer is the transport the publisher writes to; kafka.Producer satisfies it.
type RecordProducer interface {
	Produce(ctx context.Context, topic string, key, value []byte) error
}

type Publisher struct {
	producer RecordProducer
	source   string
}

func NewPublisher(producer RecordProducer, source string) *Publisher {
	return &Publisher{producer: producer, source: source}
}

// Publish wraps payload in an envelope and writes it to topic.
// key decides partitioning; an empty key falls back to the event id.
func (p *Publisher) Publish(ctx context.Context, topic, key, eventType string, payload any) (Envelope, error) {
	envelope, err := New(eventType, p.source, payload)
	if err != nil {
		return Envelope{}, err
	}

	value, err := json.Marshal(envelope)
	if err != nil {
		return Envelope{}, fmt.Errorf("events: marshal envelope: %w", err)
	}

	if key == "" {
		key = envelope.ID
	}

	if err := p.producer.Produce(ctx, topic, []byte(key), value); err != nil {
		return Envelope{}, err
	}
	return envelope, nil
}
