package repository

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"github.com/farhapartex/utube/pkg/postgres"
	"github.com/farhapartex/utube/video/internal/domain"
	"github.com/farhapartex/utube/video/internal/store"
)

// ChannelRepository works on channels in the write database.
type ChannelRepository struct {
	db *gorm.DB
}

func NewChannelRepository(db store.WriteDB) *ChannelRepository {
	return &ChannelRepository{db: db.DB}
}

// Create relies on the unique indexes on handle and owner, which are race safe unlike checking first.
func (r *ChannelRepository) Create(ctx context.Context, c *domain.Channel) error {
	err := postgres.Conn(ctx, r.db).Create(c).Error
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return domain.ErrChannelConflict
	}
	if err != nil {
		return fmt.Errorf("channels: create: %w", err)
	}
	return nil
}

func (r *ChannelRepository) ExistsForOwner(ctx context.Context, ownerUserID int64) (bool, error) {
	var count int64
	err := postgres.Conn(ctx, r.db).
		Model(&domain.Channel{}).
		Where("owner_user_id = ?", ownerUserID).
		Limit(1).
		Count(&count).Error
	if err != nil {
		return false, fmt.Errorf("channels: exists for owner: %w", err)
	}
	return count > 0, nil
}
