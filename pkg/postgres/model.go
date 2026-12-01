package postgres

import "time"

// Model holds the fields shared by every table; GORM fills the timestamps automatically.
type Model struct {
	ID        int64     `gorm:"primaryKey;autoIncrement"`
	CreatedAt time.Time `gorm:"not null;autoCreateTime"`
	UpdatedAt time.Time `gorm:"not null;autoUpdateTime"`
}
