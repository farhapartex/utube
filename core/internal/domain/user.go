package domain

import "time"

type User struct {
	BaseModel

	Name  string `gorm:"type:varchar(100);not null"`
	Email string `gorm:"type:varchar(255);not null;uniqueIndex"`
	// Password holds only the hashed value, never plain text.
	Password string    `gorm:"type:varchar(255);not null" json:"-"`
	JoinedAt time.Time `gorm:"not null;autoCreateTime"`
}

func (User) TableName() string {
	return "users"
}
