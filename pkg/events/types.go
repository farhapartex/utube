package events

import "time"

// Topic and event type names are shared by publishers and consumers, so they live in one place.
const (
	TopicNotifications = "notification.events"

	TypeNotificationTest = "notification.test"
	TypeUserSignup       = "core.user_signup"
	TypeUserActivated    = "core.user_activated"
)

type NotificationTestPayload struct {
	Message     string `json:"message"`
	RequestedBy string `json:"requested_by"`
}

// UserSignupPayload carries the raw activation token because only its hash is stored, so consumers
// cannot fetch it later. The token is single use and expires at TokenExpiresAt.
type UserSignupPayload struct {
	UserID          int64     `json:"user_id"`
	Name            string    `json:"name"`
	Email           string    `json:"email"`
	SignedUpAt      time.Time `json:"signed_up_at"`
	ActivationToken string    `json:"activation_token"`
	TokenExpiresAt  time.Time `json:"token_expires_at"`
}

type UserActivatedPayload struct {
	UserID      int64     `json:"user_id"`
	Name        string    `json:"name"`
	Email       string    `json:"email"`
	ActivatedAt time.Time `json:"activated_at"`
}
