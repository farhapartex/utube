package projector

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/farhapartex/utube/pkg/events"
	"github.com/farhapartex/utube/pkg/kafka"
	"github.com/farhapartex/utube/video/internal/readmodel"
)

type fakeCatalog struct{ upserted []*readmodel.Channel }

func (f *fakeCatalog) Upsert(_ context.Context, c *readmodel.Channel) error {
	f.upserted = append(f.upserted, c)
	return nil
}

func message(t *testing.T, eventType string, payload any) kafka.Message {
	t.Helper()
	e, err := events.New(eventType, "video", payload)
	if err != nil {
		t.Fatal(err)
	}
	value, err := e.Encode()
	if err != nil {
		t.Fatal(err)
	}
	return kafka.Message{Value: value}
}

func newProjector() (*Catalog, *fakeCatalog) {
	store := &fakeCatalog{}
	return NewCatalog(store, slog.New(slog.NewTextHandler(io.Discard, nil))), store
}

func TestChannelCreatedIsCopiedToCatalog(t *testing.T) {
	p, store := newProjector()
	created := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	err := p.Handle(context.Background(), message(t, events.TypeChannelCreated, events.ChannelPayload{
		ID: 9, OwnerUserID: 42, Handle: "janecooks", Name: "Jane", Version: 1, CreatedAt: created, UpdatedAt: created,
	}))
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}

	if len(store.upserted) != 1 {
		t.Fatalf("upserts = %d, want 1", len(store.upserted))
	}
	got := store.upserted[0]
	if got.ID != 9 || got.OwnerUserID != 42 || got.Handle != "janecooks" || got.Version != 1 || !got.CreatedAt.Equal(created) {
		t.Errorf("unexpected catalog row %+v", got)
	}
}

func TestMalformedEventsArePermanentAndUnknownTypesSkipped(t *testing.T) {
	p, store := newProjector()

	if err := p.Handle(context.Background(), kafka.Message{Value: []byte("{not json")}); !kafka.IsPermanent(err) {
		t.Errorf("malformed envelope: err = %v, want permanent", err)
	}
	if err := p.Handle(context.Background(), message(t, events.TypeChannelCreated, "not an object")); !kafka.IsPermanent(err) {
		t.Errorf("malformed payload: err = %v, want permanent", err)
	}
	if err := p.Handle(context.Background(), message(t, "video.something_new", struct{}{})); err != nil {
		t.Errorf("unknown type: err = %v, want skipped", err)
	}
	if len(store.upserted) != 0 {
		t.Error("nothing may be written for these events")
	}
}
