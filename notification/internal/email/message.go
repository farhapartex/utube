package email

import "time"

// Internal topics owned by the notification service.
const (
	TopicSend       = "notification.email.send"
	TopicDeadLetter = "notification.email.dlq"

	TypeSend       = "notification.email.send"
	TypeDeadLetter = "notification.email.dead_letter"
)

// Message is a fully rendered email; the dispatcher only delivers it, so it never needs templates.
type Message struct {
	ToAddress     string `json:"to_address"`
	ToName        string `json:"to_name"`
	Subject       string `json:"subject"`
	HTMLBody      string `json:"html_body"`
	TextBody      string `json:"text_body"`
	TemplateKey   string `json:"template_key"`
	SourceEventID string `json:"source_event_id"`
}

// DeadLetter records an email that could not be delivered, with enough context to inspect and replay it.
type DeadLetter struct {
	Message         *Message  `json:"message,omitempty"`
	RawValue        string    `json:"raw_value,omitempty"`
	Error           string    `json:"error"`
	Attempts        int       `json:"attempts"`
	FailedAt        time.Time `json:"failed_at"`
	SourceTopic     string    `json:"source_topic"`
	SourcePartition int32     `json:"source_partition"`
	SourceOffset    int64     `json:"source_offset"`
}
