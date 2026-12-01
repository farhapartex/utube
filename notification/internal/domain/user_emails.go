package domain

import "time"

// Emails sent for user account events.

var VerifyEmail = TemplateSpec[VerifyEmailData]{Key: "account.verify_email"}

type VerifyEmailData struct {
	Name          string
	AppName       string
	ActivationURL string
	ExpiresAt     time.Time
}

var AccountActivated = TemplateSpec[AccountActivatedData]{Key: "account.activated"}

type AccountActivatedData struct {
	Name        string
	AppName     string
	LoginURL    string
	ActivatedAt time.Time
}
