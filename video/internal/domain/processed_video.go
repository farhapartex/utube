package domain

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"

	"github.com/farhapartex/utube/pkg/postgres"
)

// ProcessedVideo is the HLS output of a video. Segments are not stored here: each rendition's
// playlist in object storage lists them, and the player reads that playlist directly.
type ProcessedVideo struct {
	postgres.BaseModel

	VideoID           int64      `gorm:"not null;uniqueIndex"`
	MasterManifestKey string     `gorm:"type:varchar(512);not null"`
	ThumbnailKey      string     `gorm:"type:varchar(512);not null;default:''"`
	DurationMs        int64      `gorm:"not null"`
	Renditions        Renditions `gorm:"type:jsonb;not null;default:'[]'"`
	ProcessedAt       time.Time  `gorm:"not null"`

	Video *Video `gorm:"foreignKey:VideoID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
}

func (ProcessedVideo) TableName() string {
	return "processed_videos"
}

// Rendition is one quality level of the HLS output.
type Rendition struct {
	Name         string `json:"name"`
	Width        int    `json:"width"`
	Height       int    `json:"height"`
	BandwidthBps int    `json:"bandwidth_bps"`
	PlaylistKey  string `json:"playlist_key"`
}

// Renditions is stored as a JSONB array.
type Renditions []Rendition

func (r Renditions) Value() (driver.Value, error) {
	if r == nil {
		return []byte("[]"), nil
	}
	return json.Marshal(r)
}

func (r *Renditions) Scan(src any) error {
	var data []byte
	switch v := src.(type) {
	case []byte:
		data = v
	case string:
		data = []byte(v)
	case nil:
		*r = Renditions{}
		return nil
	default:
		return errors.New("renditions: unsupported database type")
	}
	return json.Unmarshal(data, r)
}
