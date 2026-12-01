package events

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Envelope is the common shape of every event on Kafka; Payload holds the type-specific body.
type Envelope struct {
	ID         string          `json:"id"`
	Type       string          `json:"type"`
	Source     string          `json:"source"`
	OccurredAt time.Time       `json:"occurred_at"`
	Payload    json.RawMessage `json:"payload"`
}

func New(eventType, source string, payload any) (Envelope, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return Envelope{}, fmt.Errorf("events: marshal payload: %w", err)
	}

	// UUIDv7 is time-ordered, which keeps ids index friendly when stored
	id, err := uuid.NewV7()
	if err != nil {
		return Envelope{}, fmt.Errorf("events: generate id: %w", err)
	}

	return Envelope{
		ID:         id.String(),
		Type:       eventType,
		Source:     source,
		OccurredAt: time.Now().UTC(),
		Payload:    body,
	}, nil
}

func (e Envelope) Encode() ([]byte, error) {
	b, err := json.Marshal(e)
	if err != nil {
		return nil, fmt.Errorf("events: marshal envelope: %w", err)
	}
	return b, nil
}

func Decode(data []byte) (Envelope, error) {
	var e Envelope
	if err := json.Unmarshal(data, &e); err != nil {
		return Envelope{}, fmt.Errorf("events: decode envelope: %w", err)
	}
	if e.ID == "" || e.Type == "" {
		return Envelope{}, errors.New("events: envelope is missing id or type")
	}
	return e, nil
}

// DecodePayload unmarshals the envelope payload into a type-specific struct.
func DecodePayload[T any](e Envelope) (T, error) {
	var out T
	if err := json.Unmarshal(e.Payload, &out); err != nil {
		return out, fmt.Errorf("events: decode payload of %s: %w", e.Type, err)
	}
	return out, nil
}
