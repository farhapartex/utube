package events

import "time"

// Topic and event type names are shared by publishers and consumers, so they live in one place.
const (
	TopicNotifications = "notification.events"

	TypeNotificationTest = "notification.test"
	TypeUserSignup       = "core.user_signup"
)

type NotificationTestPayload struct {
	Message     string `json:"message"`
	RequestedBy string `json:"requested_by"`
}

type UserSignupPayload struct {
	UserID     int64     `json:"user_id"`
	Name       string    `json:"name"`
	Email      string    `json:"email"`
	SignedUpAt time.Time `json:"signed_up_at"`
}
