package domain

import "time"

// AuthSession is one login on one device. Its refresh tokens rotate on every refresh; revoking the
// session invalidates all of them.
type AuthSession struct {
	BaseModel

	UserID    int64      `gorm:"not null;index"`
	LoginAt   time.Time  `gorm:"not null;autoCreateTime"`
	UserAgent string     `gorm:"type:varchar(512);not null;default:''"`
	IPAddress string     `gorm:"type:varchar(45);not null;default:''"`
	RevokedAt *time.Time `gorm:"default:null"`

	User *User `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
}

func (AuthSession) TableName() string {
	return "auth_sessions"
}

func (s AuthSession) IsRevoked() bool {
	return s.RevokedAt != nil
}
