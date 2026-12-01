package domain

import (
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const TemplateAccountRegistered = "account.registered"

var ErrTemplateNotFound = errors.New("email template not found")

// EmailTemplate is stored in the email_templates collection. Subject and TextBody use text/template
// syntax; HTMLBody uses html/template, which escapes user supplied values.
type EmailTemplate struct {
	ID          bson.ObjectID `bson:"_id,omitempty"`
	Key         string        `bson:"key"`
	Name        string        `bson:"name"`
	Description string        `bson:"description"`
	Subject     string        `bson:"subject"`
	HTMLBody    string        `bson:"html_body"`
	TextBody    string        `bson:"text_body"`
	Variables   []string      `bson:"variables"`
	Version     int           `bson:"version"`
	CreatedAt   time.Time     `bson:"created_at"`
	UpdatedAt   time.Time     `bson:"updated_at"`
}

// AccountRegisteredData is the data the account.registered template renders with.
type AccountRegisteredData struct {
	Name     string
	Email    string
	AppName  string
	JoinedAt time.Time
}
