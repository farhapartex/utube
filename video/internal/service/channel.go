package service

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"github.com/farhapartex/utube/pkg/events"
	"github.com/farhapartex/utube/video/internal/domain"
)

type Transactor interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}

type ChannelStore interface {
	Create(ctx context.Context, c *domain.Channel) error
	ExistsForOwner(ctx context.Context, ownerUserID int64) (bool, error)
}

type OutboxWriter interface {
	Add(ctx context.Context, topic, key, eventType string, payload any) (events.Envelope, error)
}

type CreateChannelInput struct {
	Handle      string
	Name        string
	Description string
}

type ChannelService struct {
	tx       Transactor
	channels ChannelStore
	outbox   OutboxWriter
}

func NewChannelService(tx Transactor, channels ChannelStore, outbox OutboxWriter) *ChannelService {
	return &ChannelService{tx: tx, channels: channels, outbox: outbox}
}

// Create stores the channel and its video.channel_created event in one transaction. The relay
// publishes the event and the catalog projector copies the channel to the read database.
func (s *ChannelService) Create(ctx context.Context, ownerUserID int64, in CreateChannelInput) (*domain.Channel, error) {
	handle := domain.NormalizeHandle(in.Handle)
	if err := domain.ValidateHandle(handle); err != nil {
		return nil, err
	}

	channel := &domain.Channel{
		OwnerUserID: ownerUserID,
		Handle:      handle,
		Name:        strings.TrimSpace(in.Name),
		Description: strings.TrimSpace(in.Description),
		Version:     1,
	}

	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := s.channels.Create(ctx, channel); err != nil {
			return err
		}
		_, err := s.outbox.Add(ctx, events.TopicVideoChannels, channelKey(channel.ID), events.TypeChannelCreated, ChannelPayload(channel))
		return err
	})
	if errors.Is(err, domain.ErrChannelConflict) {
		return nil, s.explainConflict(ctx, ownerUserID)
	}
	if err != nil {
		return nil, err
	}
	return channel, nil
}

// explainConflict runs after the failed transaction is rolled back, because Postgres rejects every
// statement in a transaction once one has failed.
func (s *ChannelService) explainConflict(ctx context.Context, ownerUserID int64) error {
	exists, err := s.channels.ExistsForOwner(ctx, ownerUserID)
	if err != nil {
		return err
	}
	if exists {
		return domain.ErrChannelExists
	}
	return domain.ErrHandleTaken
}

func ChannelPayload(c *domain.Channel) events.ChannelPayload {
	return events.ChannelPayload{
		ID:          c.ID,
		OwnerUserID: c.OwnerUserID,
		Handle:      c.Handle,
		Name:        c.Name,
		Description: c.Description,
		Version:     c.Version,
		CreatedAt:   c.CreatedAt,
		UpdatedAt:   c.UpdatedAt,
	}
}

// channelKey partitions a channel's events together so they are consumed in order.
func channelKey(id int64) string {
	return strconv.FormatInt(id, 10)
}
