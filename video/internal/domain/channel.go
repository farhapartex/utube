package domain

import "github.com/farhapartex/utube/pkg/postgres"

// Channel belongs to a user of the core service. OwnerUserID has no foreign key because users live
// in another service's database; it is taken from the access token's subject.
type Channel struct {
	postgres.BaseModel

	OwnerUserID int64 `gorm:"not null;index"`
	// Handle is the unique public name in URLs, stored lowercase, e.g. "janecooks".
	Handle      string `gorm:"type:varchar(30);not null;uniqueIndex"`
	Name        string `gorm:"type:varchar(100);not null"`
	Description string `gorm:"type:text;not null;default:''"`
	// Version increases on every change so the read model applies events in order and only once.
	Version int64 `gorm:"not null;default:1"`
}

func (Channel) TableName() string {
	return "channels"
}
