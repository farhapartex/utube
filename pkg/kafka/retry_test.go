package kafka

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"
)

var quiet = slog.New(slog.NewTextHandler(io.Discard, nil))

var fastRetry = RetryPolicy{InitialBackoff: time.Millisecond, MaxBackoff: 2 * time.Millisecond}

func TestRetryUntilDoneRetriesTemporaryErrors(t *testing.T) {
	calls := 0
	h := RetryUntilDone(func(context.Context, Message) error {
		calls++
		if calls < 3 {
			return errors.New("db down")
		}
		return nil
	}, fastRetry, quiet)

	if err := h(context.Background(), Message{}); err != nil || calls != 3 {
		t.Fatalf("err = %v after %d calls, want success on the third", err, calls)
	}
}

func TestRetryUntilDoneStopsOnPermanentError(t *testing.T) {
	calls := 0
	h := RetryUntilDone(func(context.Context, Message) error {
		calls++
		return Permanent(errors.New("bad json"))
	}, fastRetry, quiet)

	if err := h(context.Background(), Message{}); !IsPermanent(err) || calls != 1 {
		t.Fatalf("err = %v after %d calls, want one call and a permanent error", err, calls)
	}
}

func TestRetryUntilDoneStopsWhenContextEnds(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	h := RetryUntilDone(func(context.Context, Message) error { return errors.New("db down") }, fastRetry, quiet)

	if err := h(ctx, Message{}); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want the context error so the batch is redelivered", err)
	}
}
