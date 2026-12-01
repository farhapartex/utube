package domain

import "time"

type User struct {
	BaseModel

	Name  string `gorm:"type:varchar(100);not null"`
	Email string `gorm:"type:varchar(255);not null;uniqueIndex"`
	// Password holds only the hashed value, never plain text.
	Password string    `gorm:"type:varchar(255);not null" json:"-"`
	JoinedAt time.Time `gorm:"not null;autoCreateTime"`
	// IsActive stays false until the account is activated; ActivatedAt records when that happened.
	IsActive    bool       `gorm:"not null;default:false"`
	ActivatedAt *time.Time `gorm:"default:null"`
}

func (User) TableName() string {
	return "users"
}
