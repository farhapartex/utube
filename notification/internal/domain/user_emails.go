package domain

import "time"

// Emails sent for user account events.

var AccountRegistered = TemplateSpec[AccountRegisteredData]{Key: "account.registered"}

type AccountRegisteredData struct {
	Name     string
	Email    string
	AppName  string
	JoinedAt time.Time
}
