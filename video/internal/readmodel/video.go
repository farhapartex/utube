package readmodel

import (
	"database/sql/driver"
	"time"

	"github.com/farhapartex/utube/pkg/postgres"
	"github.com/farhapartex/utube/video/internal/domain"
)

// Video is a published video. Only processed videos exist in the read database, so there is no
// status: a row here means the video can be watched. Channel fields are copied in so a watch page
// or channel listing is served without joins.
type Video struct {
	ID            int64  `gorm:"primaryKey;autoIncrement:false"`
	ChannelID     int64  `gorm:"not null;index:idx_videos_channel_published,priority:1"`
	ChannelHandle string `gorm:"type:varchar(30);not null"`
	ChannelName   string `gorm:"type:varchar(100);not null"`

	// Metadata is what viewers see about the video; it is JSONB so new fields need no migration.
	Metadata VideoMetadata `gorm:"type:jsonb;not null"`

	MasterManifestKey string            `gorm:"type:varchar(512);not null"`
	Renditions        domain.Renditions `gorm:"type:jsonb;not null;default:'[]'"`
	// PublishedAt is when processing finished; channel listings sort by it.
	PublishedAt time.Time `gorm:"not null;index:idx_videos_channel_published,priority:2,sort:desc"`

	// Version is the last write side version applied; older or repeated updates are ignored.
	Version   int64     `gorm:"not null"`
	CreatedAt time.Time `gorm:"not null"`
	UpdatedAt time.Time `gorm:"not null"`
}

func (Video) TableName() string {
	return "videos"
}

// VideoMetadata is stored in the videos.metadata JSONB column.
type VideoMetadata struct {
	Title        string `json:"title"`
	Description  string `json:"description"`
	ThumbnailKey string `json:"thumbnail_key"`
	DurationMs   int64  `json:"duration_ms"`
}

func (m VideoMetadata) Value() (driver.Value, error) {
	return postgres.JSONValue(m)
}

func (m *VideoMetadata) Scan(src any) error {
	return postgres.ScanJSON(src, m)
}
