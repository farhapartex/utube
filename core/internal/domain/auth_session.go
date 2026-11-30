package domain

import "time"

type AuthSession struct {
	BaseModel

	UserID  int64     `gorm:"not null;index"`
	LoginAt time.Time `gorm:"not null;autoCreateTime"`

	User *User `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
}

func (AuthSession) TableName() string {
	return "auth_sessions"
}
