package events

// Topic and event type names are shared by publishers and consumers, so they live in one place.
const (
	TopicNotifications = "notification.events"

	TypeNotificationTest = "notification.test"
)

type NotificationTestPayload struct {
	Message     string `json:"message"`
	RequestedBy string `json:"requested_by"`
}
