package events

import "time"

// Topic and event type names are shared by publishers and consumers, so they live in one place.
const (
	TopicNotifications = "notification.events"
	// TopicAuthEvents carries security events every service must act on, such as revoked sessions.
	TopicAuthEvents = "core.auth.events"
	// TopicVideoChannels carries channel changes; the video catalog projector copies them to the read db.
	TopicVideoChannels = "video.channel.events"

	TypeNotificationTest = "notification.test"
	TypeUserSignup       = "core.user_signup"
	TypeUserActivated    = "core.user_activated"
	TypeSessionRevoked   = "core.session_revoked"
	TypeChannelCreated   = "video.channel_created"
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

const (
	RevokeReasonLogout             = "logout"
	RevokeReasonRefreshTokenReused = "refresh_token_reused"
)

// SessionRevokedPayload tells services to reject access tokens of the session. Tokens cannot outlive
// TokensValidUntil, so a service only needs to remember the revocation until then.
type SessionRevokedPayload struct {
	SessionID        int64     `json:"session_id"`
	UserID           int64     `json:"user_id"`
	Reason           string    `json:"reason"`
	RevokedAt        time.Time `json:"revoked_at"`
	TokensValidUntil time.Time `json:"tokens_valid_until"`
}

// ChannelPayload is the full channel state, so a consumer can build its copy from any single event.
// Version orders events: a consumer ignores one older than what it already applied.
type ChannelPayload struct {
	ID          int64     `json:"id"`
	OwnerUserID int64     `json:"owner_user_id"`
	Handle      string    `json:"handle"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Version     int64     `json:"version"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
