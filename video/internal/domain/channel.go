package domain

import (
	"regexp"
	"strings"

	"github.com/farhapartex/utube/pkg/postgres"
)

// Channel belongs to a user of the core service. OwnerUserID has no foreign key because users live
// in another service's database; it is taken from the access token's subject. A user has one channel.
type Channel struct {
	postgres.BaseModel

	OwnerUserID int64 `gorm:"not null;uniqueIndex"`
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

// handlePattern allows 3 to 30 lowercase letters, digits, dots and underscores, starting with a
// letter or digit.
var handlePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._]{2,29}$`)

// NormalizeHandle makes handles comparable, so "@JaneCooks" and "janecooks" are the same handle.
func NormalizeHandle(h string) string {
	return strings.ToLower(strings.TrimPrefix(strings.TrimSpace(h), "@"))
}

func ValidateHandle(normalized string) error {
	if !handlePattern.MatchString(normalized) {
		return ErrInvalidHandle
	}
	return nil
}
