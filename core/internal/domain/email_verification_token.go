package domain

import "time"

// EmailVerificationToken is a single-use activation token. Only the SHA-256 hash of the token
// sent by email is stored, so the table cannot be used to activate accounts if it leaks.
type EmailVerificationToken struct {
	BaseModel

	UserID    int64      `gorm:"not null;index"`
	TokenHash string     `gorm:"type:char(64);not null;uniqueIndex"`
	ExpiresAt time.Time  `gorm:"not null"`
	UsedAt    *time.Time `gorm:"default:null"`

	User *User `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
}

func (EmailVerificationToken) TableName() string {
	return "email_verification_tokens"
}

func (t EmailVerificationToken) IsExpired(now time.Time) bool {
	return !now.Before(t.ExpiresAt)
}
