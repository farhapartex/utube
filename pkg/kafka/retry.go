package kafka

import (
	"context"
	"errors"
	"log/slog"
	"time"
)

type permanentError struct{ err error }

func (e permanentError) Error() string { return e.err.Error() }
func (e permanentError) Unwrap() error { return e.err }

// Permanent marks an error that retrying cannot fix, such as a malformed message.
func Permanent(err error) error {
	if err == nil {
		return nil
	}
	return permanentError{err}
}

func IsPermanent(err error) bool {
	var p permanentError
	return errors.As(err, &p)
}

type RetryPolicy struct {
	InitialBackoff time.Duration
	MaxBackoff     time.Duration
}

// RetryUntilDone wraps a handler whose messages must not be lost, such as a projection. Temporary
// errors are retried with backoff until they succeed or ctx ends; then the batch stays uncommitted and
// is redelivered. Retrying in place blocks only that partition, which keeps its messages in order.
// Permanent errors are returned at once so one bad message cannot block a partition forever.
func RetryUntilDone(h MessageHandler, p RetryPolicy, log *slog.Logger) MessageHandler {
	return func(ctx context.Context, msg Message) error {
		backoff := p.InitialBackoff
		for attempt := 1; ; attempt++ {
			err := h(ctx, msg)
			if err == nil || IsPermanent(err) {
				return err
			}

			log.WarnContext(ctx, "message handling failed, retrying",
				"topic", msg.Topic, "partition", msg.Partition, "offset", msg.Offset,
				"attempt", attempt, "backoff", backoff, "error", err)

			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(backoff):
			}
			backoff = min(backoff*2, p.MaxBackoff)
		}
	}
}
