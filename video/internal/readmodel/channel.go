// Package readmodel holds the tables of the read database: the published catalog. Rows are copied
// from the write database by the video engine only; API requests never write here.
package readmodel

import "time"

// Channel is the channel page view. ID matches the write side, so projections upsert by id.
type Channel struct {
	ID          int64  `gorm:"primaryKey;autoIncrement:false"`
	OwnerUserID int64  `gorm:"not null;index"`
	Handle      string `gorm:"type:varchar(30);not null;uniqueIndex"`
	Name        string `gorm:"type:varchar(100);not null"`
	Description string `gorm:"type:text;not null;default:''"`
	// VideoCount is the number of published videos, precomputed so channel pages never count rows.
	VideoCount int64 `gorm:"not null;default:0"`
	// Version is the last write side version applied; older or repeated events are ignored.
	Version   int64     `gorm:"not null"`
	CreatedAt time.Time `gorm:"not null"`
	UpdatedAt time.Time `gorm:"not null"`
}

func (Channel) TableName() string {
	return "channels"
}
