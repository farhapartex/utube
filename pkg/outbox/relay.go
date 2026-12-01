package outbox

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/farhapartex/utube/pkg/events"
)

const maxErrorLength = 1000

type RelayConfig struct {
	PollInterval time.Duration
	BatchSize    int
	// PublishTimeout bounds each Kafka write so an outage never keeps the batch transaction open.
	PublishTimeout  time.Duration
	Retention       time.Duration
	CleanupInterval time.Duration
}

// Relay publishes pending outbox rows to Kafka in insertion order. Rows are locked with
// FOR UPDATE SKIP LOCKED, so several replicas can run a relay without publishing a row twice.
// Delivery is at-least-once: a crash after publishing but before marking a row resends it,
// which consumers handle by de-duplicating on the event id.
type Relay struct {
	db       *gorm.DB
	producer events.RecordProducer
	cfg      RelayConfig
	log      *slog.Logger
}

func NewRelay(db *gorm.DB, producer events.RecordProducer, cfg RelayConfig, log *slog.Logger) *Relay {
	return &Relay{db: db, producer: producer, cfg: cfg, log: log.With("component", "outbox-relay")}
}

// Run publishes until ctx is cancelled. A full batch is followed immediately by the next one so a
// backlog drains quickly; otherwise the relay waits for the poll interval.
func (r *Relay) Run(ctx context.Context) error {
	r.log.Info("outbox relay started", "poll_interval", r.cfg.PollInterval, "batch_size", r.cfg.BatchSize)
	lastCleanup := time.Now()

	for {
		published, err := r.publishBatch(ctx)
		if err != nil && ctx.Err() == nil {
			r.log.Error("outbox batch failed", "error", err)
		}

		if time.Since(lastCleanup) >= r.cfg.CleanupInterval {
			r.cleanup(ctx)
			lastCleanup = time.Now()
		}

		if err == nil && published == r.cfg.BatchSize {
			continue
		}

		select {
		case <-ctx.Done():
			r.log.Info("outbox relay stopped")
			return nil
		case <-time.After(r.cfg.PollInterval):
		}
	}
}

func (r *Relay) publishBatch(ctx context.Context) (int, error) {
	published := 0

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var rows []Event
		err := tx.Clauses(clause.Locking{Strength: clause.LockingStrengthUpdate, Options: clause.LockingOptionsSkipLocked}).
			Where("published_at IS NULL").
			Order("id").
			Limit(r.cfg.BatchSize).
			Find(&rows).Error
		if err != nil {
			return fmt.Errorf("outbox: select pending: %w", err)
		}

		for _, row := range rows {
			if err := r.publish(ctx, row); err != nil {
				// stop at the first failure so later events of the same key never overtake this one
				return r.recordFailure(tx, row, err)
			}

			now := time.Now().UTC()
			if err := tx.Model(&Event{}).Where("id = ?", row.ID).Updates(map[string]any{
				"published_at": now,
				"attempts":     gorm.Expr("attempts + 1"),
				"last_error":   "",
			}).Error; err != nil {
				return fmt.Errorf("outbox: mark %s published: %w", row.EventID, err)
			}
			published++
		}
		return nil
	})

	if published > 0 {
		r.log.Debug("outbox events published", "count", published)
	}
	return published, err
}

func (r *Relay) publish(ctx context.Context, row Event) error {
	ctx, cancel := context.WithTimeout(ctx, r.cfg.PublishTimeout)
	defer cancel()
	return r.producer.Produce(ctx, row.Topic, []byte(row.MessageKey), row.Payload)
}

// recordFailure keeps the row pending with the error so the next poll retries it.
func (r *Relay) recordFailure(tx *gorm.DB, row Event, cause error) error {
	msg := cause.Error()
	if len(msg) > maxErrorLength {
		msg = msg[:maxErrorLength]
	}

	r.log.Warn("outbox publish failed, will retry", "event_id", row.EventID, "type", row.EventType, "attempts", row.Attempts+1, "error", cause)

	return tx.Model(&Event{}).Where("id = ?", row.ID).Updates(map[string]any{
		"attempts":   gorm.Expr("attempts + 1"),
		"last_error": msg,
	}).Error
}

// cleanup removes published rows older than the retention window to keep the table small.
func (r *Relay) cleanup(ctx context.Context) {
	cutoff := time.Now().UTC().Add(-r.cfg.Retention)
	res := r.db.WithContext(ctx).Where("published_at IS NOT NULL AND published_at < ?", cutoff).Delete(&Event{})
	if res.Error != nil {
		r.log.Error("outbox cleanup failed", "error", res.Error)
		return
	}
	if res.RowsAffected > 0 {
		r.log.Info("outbox cleanup removed published events", "count", res.RowsAffected)
	}
}
