package domain

import "time"

// RefreshToken is single use: a refresh marks it used and issues the next one in the same session.
// Presenting a used token again means it was copied, so the whole session is revoked.
type RefreshToken struct {
	BaseModel

	SessionID int64      `gorm:"not null;index"`
	TokenHash string     `gorm:"type:char(64);not null;uniqueIndex"`
	ExpiresAt time.Time  `gorm:"not null"`
	UsedAt    *time.Time `gorm:"default:null"`

	Session *AuthSession `gorm:"foreignKey:SessionID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
}

func (RefreshToken) TableName() string {
	return "refresh_tokens"
}

func (t RefreshToken) IsExpired(now time.Time) bool {
	return !now.Before(t.ExpiresAt)
}
