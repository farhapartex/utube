package repository

import (
	"context"
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/farhapartex/utube/pkg/postgres"
	"github.com/farhapartex/utube/video/internal/readmodel"
	"github.com/farhapartex/utube/video/internal/store"
)

// CatalogChannelRepository works on channels in the read database.
type CatalogChannelRepository struct {
	db *gorm.DB
}

func NewCatalogChannelRepository(db store.ReadDB) *CatalogChannelRepository {
	return &CatalogChannelRepository{db: db.DB}
}

// Upsert inserts the channel or updates it when c is newer than the stored copy. Repeated or out of
// order events change nothing, so the projection is idempotent. VideoCount is maintained separately
// and never overwritten here.
func (r *CatalogChannelRepository) Upsert(ctx context.Context, c *readmodel.Channel) error {
	err := postgres.Conn(ctx, r.db).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "id"}},
			DoUpdates: clause.AssignmentColumns([]string{"owner_user_id", "handle", "name", "description", "version", "updated_at"}),
			Where: clause.Where{Exprs: []clause.Expression{
				clause.Expr{SQL: "channels.version < excluded.version"},
			}},
		}).
		Create(c).Error
	if err != nil {
		return fmt.Errorf("catalog channels: upsert: %w", err)
	}
	return nil
}
