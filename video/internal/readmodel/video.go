package readmodel

import (
	"time"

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

	Title       string `gorm:"type:varchar(100);not null"`
	Description string `gorm:"type:text;not null;default:''"`

	MasterManifestKey string            `gorm:"type:varchar(512);not null"`
	ThumbnailKey      string            `gorm:"type:varchar(512);not null;default:''"`
	DurationMs        int64             `gorm:"not null"`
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
