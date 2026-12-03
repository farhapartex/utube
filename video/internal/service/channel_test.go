package service

import (
	"context"
	"errors"
	"testing"

	"github.com/farhapartex/utube/pkg/events"
	"github.com/farhapartex/utube/video/internal/domain"
)

type fakeTx struct{ committed bool }

func (f *fakeTx) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	err := fn(ctx)
	f.committed = err == nil
	return err
}

type fakeChannelStore struct {
	createErr   error
	ownerHasOne bool
	created     *domain.Channel
}

func (f *fakeChannelStore) Create(_ context.Context, c *domain.Channel) error {
	if f.createErr != nil {
		return f.createErr
	}
	c.ID = 9
	f.created = c
	return nil
}

func (f *fakeChannelStore) ExistsForOwner(context.Context, int64) (bool, error) {
	return f.ownerHasOne, nil
}

type outboxCall struct {
	topic, key, eventType string
	payload               any
}

type fakeOutbox struct{ calls []outboxCall }

func (f *fakeOutbox) Add(_ context.Context, topic, key, eventType string, payload any) (events.Envelope, error) {
	f.calls = append(f.calls, outboxCall{topic, key, eventType, payload})
	return events.Envelope{}, nil
}

func TestCreateChannelStoresChannelAndEvent(t *testing.T) {
	tx, store, outbox := &fakeTx{}, &fakeChannelStore{}, &fakeOutbox{}
	svc := NewChannelService(tx, store, outbox)

	c, err := svc.Create(context.Background(), 42, CreateChannelInput{Handle: "@JaneCooks", Name: " Jane ", Description: " Recipes "})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	if c.OwnerUserID != 42 || c.Handle != "janecooks" || c.Name != "Jane" || c.Description != "Recipes" || c.Version != 1 {
		t.Errorf("unexpected channel %+v", c)
	}
	if !tx.committed || len(outbox.calls) != 1 {
		t.Fatalf("channel and event must commit together, committed=%v events=%d", tx.committed, len(outbox.calls))
	}
	call := outbox.calls[0]
	if call.topic != events.TopicVideoChannels || call.eventType != events.TypeChannelCreated || call.key != "9" {
		t.Errorf("unexpected event %+v", call)
	}
	if p := call.payload.(events.ChannelPayload); p.ID != 9 || p.Handle != "janecooks" || p.Version != 1 {
		t.Errorf("unexpected payload %+v", p)
	}
}

func TestCreateChannelErrors(t *testing.T) {
	cases := map[string]struct {
		handle string
		store  *fakeChannelStore
		want   error
	}{
		"invalid handle":  {"j!", &fakeChannelStore{}, domain.ErrInvalidHandle},
		"handle taken":    {"janecooks", &fakeChannelStore{createErr: domain.ErrChannelConflict}, domain.ErrHandleTaken},
		"already has one": {"janecooks", &fakeChannelStore{createErr: domain.ErrChannelConflict, ownerHasOne: true}, domain.ErrChannelExists},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			outbox := &fakeOutbox{}
			_, err := NewChannelService(&fakeTx{}, tc.store, outbox).Create(context.Background(), 42, CreateChannelInput{Handle: tc.handle, Name: "Jane"})
			if !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
			if len(outbox.calls) != 0 {
				t.Error("a failed create must not publish an event")
			}
		})
	}
}
