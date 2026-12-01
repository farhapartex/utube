package consumer

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/farhapartex/utube/notification/internal/email"
	"github.com/farhapartex/utube/pkg/events"
	"github.com/farhapartex/utube/pkg/kafka"
)

type MailSender interface {
	Send(ctx context.Context, m email.Message) error
}

type DeadLetterPublisher interface {
	Publish(ctx context.Context, topic, key, eventType string, payload any) (events.Envelope, error)
}

type RetryPolicy struct {
	MaxAttempts int
	// Backoff is the wait before the second attempt; it doubles for every attempt after that.
	Backoff time.Duration
}

// EmailDispatcher delivers queued emails. A failed send is retried with exponential backoff, and
// after the last attempt the email is moved to the dead-letter topic for inspection.
type EmailDispatcher struct {
	sender MailSender
	dlq    DeadLetterPublisher
	retry  RetryPolicy
	log    *slog.Logger
}

func NewEmailDispatcher(sender MailSender, dlq DeadLetterPublisher, retry RetryPolicy, log *slog.Logger) *EmailDispatcher {
	return &EmailDispatcher{sender: sender, dlq: dlq, retry: retry, log: log.With("component", "email-dispatcher")}
}

func (d *EmailDispatcher) Handle(ctx context.Context, msg kafka.Message) error {
	envelope, err := events.Decode(msg.Value)
	if err != nil {
		return d.deadLetter(ctx, msg, nil, err, 0)
	}
	m, err := events.DecodePayload[email.Message](envelope)
	if err != nil {
		return d.deadLetter(ctx, msg, nil, err, 0)
	}

	log := d.log.With("to", m.ToAddress, "template", m.TemplateKey, "source_event_id", m.SourceEventID)

	var sendErr error
	for attempt := 1; attempt <= d.retry.MaxAttempts; attempt++ {
		sendErr = d.sender.Send(ctx, m)
		if sendErr == nil {
			log.InfoContext(ctx, "email sent", "attempt", attempt)
			return nil
		}

		log.WarnContext(ctx, "email send failed", "attempt", attempt, "max_attempts", d.retry.MaxAttempts, "error", sendErr)
		if attempt == d.retry.MaxAttempts {
			break
		}

		// shutdown aborts the wait; the message stays uncommitted and is redelivered on restart
		wait := d.retry.Backoff << (attempt - 1)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(wait):
		}
	}

	return d.deadLetter(ctx, msg, &m, sendErr, d.retry.MaxAttempts)
}

func (d *EmailDispatcher) deadLetter(ctx context.Context, msg kafka.Message, m *email.Message, cause error, attempts int) error {
	letter := email.DeadLetter{
		Message:         m,
		Error:           cause.Error(),
		Attempts:        attempts,
		FailedAt:        time.Now().UTC(),
		SourceTopic:     msg.Topic,
		SourcePartition: msg.Partition,
		SourceOffset:    msg.Offset,
	}
	if m == nil {
		// undecodable messages are kept raw so nothing is lost
		letter.RawValue = string(msg.Value)
	}

	if _, err := d.dlq.Publish(ctx, email.TopicDeadLetter, string(msg.Key), email.TypeDeadLetter, letter); err != nil {
		return fmt.Errorf("email dispatcher: publish dead letter: %w (original error: %v)", err, cause)
	}

	d.log.ErrorContext(ctx, "email moved to dead-letter topic",
		"topic", email.TopicDeadLetter,
		"attempts", attempts,
		"error", cause,
		"source_partition", msg.Partition,
		"source_offset", msg.Offset,
	)
	return nil
}
