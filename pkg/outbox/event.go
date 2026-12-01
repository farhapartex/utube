// Package outbox implements the transactional outbox: events are written to a table in the same
// transaction as the data they describe, and a relay publishes them to Kafka afterwards. This keeps
// the database and Kafka consistent without distributed transactions.
package outbox

import (
	"encoding/json"
	"time"
)

// Event is one row of outbox_events. Payload holds the complete encoded envelope that is sent to Kafka.
type Event struct {
	ID          int64           `gorm:"primaryKey;autoIncrement;index:idx_outbox_events_pending,where:published_at IS NULL"`
	EventID     string          `gorm:"type:uuid;not null;uniqueIndex"`
	Topic       string          `gorm:"type:varchar(255);not null"`
	MessageKey  string          `gorm:"type:varchar(255);not null"`
	EventType   string          `gorm:"type:varchar(255);not null"`
	Payload     json.RawMessage `gorm:"type:jsonb;not null"`
	Attempts    int             `gorm:"not null;default:0"`
	LastError   string          `gorm:"type:text;not null;default:''"`
	CreatedAt   time.Time       `gorm:"not null;autoCreateTime"`
	PublishedAt *time.Time      `gorm:"index"`
}

func (Event) TableName() string {
	return "outbox_events"
}
