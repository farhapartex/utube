// Package projector copies data from the write database to the read database by consuming the
// events the write side publishes. It is the only writer of the read database.
package projector

import (
	"context"
	"log/slog"

	"github.com/farhapartex/utube/pkg/events"
	"github.com/farhapartex/utube/pkg/kafka"
	"github.com/farhapartex/utube/video/internal/readmodel"
)

type CatalogChannels interface {
	Upsert(ctx context.Context, c *readmodel.Channel) error
}

type route func(ctx context.Context, e events.Envelope) error

type Catalog struct {
	routes map[string]route
	log    *slog.Logger
}

func NewCatalog(channels CatalogChannels, log *slog.Logger) *Catalog {
	return &Catalog{
		routes: map[string]route{
			events.TypeChannelCreated: upsertChannel(channels),
		},
		log: log.With("component", "catalog-projector"),
	}
}

// Handle applies one event. Malformed events are permanent errors and are skipped after logging;
// database errors are returned so the caller retries them.
func (p *Catalog) Handle(ctx context.Context, msg kafka.Message) error {
	envelope, err := events.Decode(msg.Value)
	if err != nil {
		return kafka.Permanent(err)
	}

	apply, ok := p.routes[envelope.Type]
	if !ok {
		p.log.WarnContext(ctx, "skipping unhandled event type", "event_type", envelope.Type, "event_id", envelope.ID)
		return nil
	}
	if err := apply(ctx, envelope); err != nil {
		return err
	}

	p.log.InfoContext(ctx, "event projected", "event_type", envelope.Type, "event_id", envelope.ID)
	return nil
}

func upsertChannel(channels CatalogChannels) route {
	return func(ctx context.Context, e events.Envelope) error {
		c, err := events.DecodePayload[events.ChannelPayload](e)
		if err != nil {
			return kafka.Permanent(err)
		}
		return channels.Upsert(ctx, &readmodel.Channel{
			ID:          c.ID,
			OwnerUserID: c.OwnerUserID,
			Handle:      c.Handle,
			Name:        c.Name,
			Description: c.Description,
			Version:     c.Version,
			CreatedAt:   c.CreatedAt,
			UpdatedAt:   c.UpdatedAt,
		})
	}
}
