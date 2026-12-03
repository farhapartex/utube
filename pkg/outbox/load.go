package outbox

import (
	"time"

	"github.com/farhapartex/utube/pkg/config"
)

func LoadRelayConfig(l *config.Loader) RelayConfig {
	return RelayConfig{
		PollInterval:    l.Duration("OUTBOX_POLL_INTERVAL", 500*time.Millisecond),
		BatchSize:       l.Int("OUTBOX_BATCH_SIZE", 100),
		PublishTimeout:  l.Duration("OUTBOX_PUBLISH_TIMEOUT", 5*time.Second),
		Retention:       l.Duration("OUTBOX_RETENTION", 7*24*time.Hour),
		CleanupInterval: l.Duration("OUTBOX_CLEANUP_INTERVAL", time.Hour),
	}
}
