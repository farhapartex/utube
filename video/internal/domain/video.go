package domain

import (
	"time"

	"github.com/farhapartex/utube/pkg/postgres"
)

type VideoStatus string

// A video moves draft -> uploaded -> processing -> ready, or to failed from uploaded or processing.
const (
	VideoStatusDraft      VideoStatus = "draft"
	VideoStatusUploaded   VideoStatus = "uploaded"
	VideoStatusProcessing VideoStatus = "processing"
	VideoStatusReady      VideoStatus = "ready"
	VideoStatusFailed     VideoStatus = "failed"
)

// Video is the creator's upload. RawObjectKey points at the original file in object storage, which
// is processed into HLS renditions described by ProcessedVideo.
type Video struct {
	postgres.BaseModel

	ChannelID   int64       `gorm:"not null;index"`
	Title       string      `gorm:"type:varchar(100);not null"`
	Description string      `gorm:"type:text;not null;default:''"`
	Status      VideoStatus `gorm:"type:varchar(20);not null;default:'draft';check:chk_videos_status,status IN ('draft','uploaded','processing','ready','failed')"`

	RawObjectKey   string     `gorm:"type:varchar(512);not null"`
	RawContentType string     `gorm:"type:varchar(100);not null;default:''"`
	RawSizeBytes   *int64     `gorm:"default:null"`
	UploadedAt     *time.Time `gorm:"default:null"`
	FailureReason  string     `gorm:"type:text;not null;default:''"`

	// Version increases on every change so the read model applies events in order and only once.
	Version int64 `gorm:"not null;default:1"`

	Channel *Channel `gorm:"foreignKey:ChannelID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
}

func (Video) TableName() string {
	return "videos"
}
