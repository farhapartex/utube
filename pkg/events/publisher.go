package events

import "context"

// RecordProducer is the transport the publisher writes to; kafka.Producer satisfies it.
type RecordProducer interface {
	Produce(ctx context.Context, topic string, key, value []byte) error
}

// Publisher writes events to Kafka immediately. Use it only when the event is not tied to a
// database write; otherwise use the transactional outbox so the event and the data commit together.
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

	value, err := envelope.Encode()
	if err != nil {
		return Envelope{}, err
	}

	if err := p.producer.Produce(ctx, topic, []byte(PartitionKey(key, envelope)), value); err != nil {
		return Envelope{}, err
	}
	return envelope, nil
}

// PartitionKey returns key, or the event id when key is empty.
func PartitionKey(key string, e Envelope) string {
	if key == "" {
		return e.ID
	}
	return key
}
