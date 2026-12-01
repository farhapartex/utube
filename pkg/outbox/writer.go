package outbox

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"github.com/farhapartex/utube/pkg/events"
	"github.com/farhapartex/utube/pkg/postgres"
)

// Writer stores events in the outbox. Call Add inside TxManager.WithinTx so the event commits or
// rolls back together with the business data.
type Writer struct {
	db     *gorm.DB
	source string
}

func NewWriter(db *gorm.DB, source string) *Writer {
	return &Writer{db: db, source: source}
}

// Add records an event for publishing; key decides the Kafka partition and defaults to the event id.
func (w *Writer) Add(ctx context.Context, topic, key, eventType string, payload any) (events.Envelope, error) {
	envelope, err := events.New(eventType, w.source, payload)
	if err != nil {
		return events.Envelope{}, err
	}

	value, err := envelope.Encode()
	if err != nil {
		return events.Envelope{}, err
	}

	row := Event{
		EventID:    envelope.ID,
		Topic:      topic,
		MessageKey: events.PartitionKey(key, envelope),
		EventType:  eventType,
		Payload:    value,
	}
	if err := postgres.Conn(ctx, w.db).Create(&row).Error; err != nil {
		return events.Envelope{}, fmt.Errorf("outbox: add %s: %w", eventType, err)
	}
	return envelope, nil
}
