package email

import (
	"context"
	"fmt"
	"time"

	"github.com/wneessen/go-mail"
)

const headerSourceEventID mail.Header = "X-Utube-Source-Event-Id"

type SMTPConfig struct {
	Host        string
	Port        int
	Username    string
	Password    string
	FromAddress string
	FromName    string
	TLSPolicy   string
	Timeout     time.Duration
}

type SMTPSender struct {
	cfg  SMTPConfig
	opts []mail.Option
}

func NewSMTPSender(cfg SMTPConfig) (*SMTPSender, error) {
	policy, err := parseTLSPolicy(cfg.TLSPolicy)
	if err != nil {
		return nil, err
	}

	opts := []mail.Option{
		mail.WithPort(cfg.Port),
		mail.WithTLSPolicy(policy),
		mail.WithTimeout(cfg.Timeout),
	}
	if cfg.Username != "" {
		opts = append(opts,
			mail.WithSMTPAuth(mail.SMTPAuthPlain),
			mail.WithUsername(cfg.Username),
			mail.WithPassword(cfg.Password),
		)
	}

	return &SMTPSender{cfg: cfg, opts: opts}, nil
}

// Send opens a connection per message; a go-mail client is not safe for concurrent use and the
// dispatcher sends from several partitions in parallel.
func (s *SMTPSender) Send(ctx context.Context, m Message) error {
	msg := mail.NewMsg()
	if err := msg.FromFormat(s.cfg.FromName, s.cfg.FromAddress); err != nil {
		return fmt.Errorf("smtp: from address: %w", err)
	}
	if err := msg.AddToFormat(m.ToName, m.ToAddress); err != nil {
		return fmt.Errorf("smtp: to address: %w", err)
	}
	msg.Subject(m.Subject)
	msg.SetBodyString(mail.TypeTextPlain, m.TextBody)
	msg.AddAlternativeString(mail.TypeTextHTML, m.HTMLBody)
	if m.SourceEventID != "" {
		msg.SetGenHeader(headerSourceEventID, m.SourceEventID)
	}

	client, err := mail.NewClient(s.cfg.Host, s.opts...)
	if err != nil {
		return fmt.Errorf("smtp: client: %w", err)
	}
	if err := client.DialAndSendWithContext(ctx, msg); err != nil {
		return fmt.Errorf("smtp: send: %w", err)
	}
	return nil
}

func parseTLSPolicy(policy string) (mail.TLSPolicy, error) {
	switch policy {
	case "none":
		return mail.NoTLS, nil
	case "opportunistic":
		return mail.TLSOpportunistic, nil
	case "mandatory", "":
		return mail.TLSMandatory, nil
	default:
		return 0, fmt.Errorf("smtp: unknown tls policy %q, use none, opportunistic or mandatory", policy)
	}
}
