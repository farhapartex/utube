package service

import (
	"context"

	"github.com/farhapartex/utube/notification/internal/domain"
	"github.com/farhapartex/utube/pkg/events"
)

type EmailSender interface {
	Send(ctx context.Context, req EmailRequest) error
}

type LinkBuilder interface {
	ActivationURL(token string) string
	LoginURL() string
}

// UserEventService decides which notifications a user event produces.
type UserEventService struct {
	emails  EmailSender
	links   LinkBuilder
	appName string
}

func NewUserEventService(emails EmailSender, links LinkBuilder, appName string) *UserEventService {
	return &UserEventService{emails: emails, links: links, appName: appName}
}

func (s *UserEventService) OnSignup(ctx context.Context, eventID string, p events.UserSignupPayload) error {
	to := Recipient{Address: p.Email, Name: p.Name}
	data := domain.VerifyEmailData{
		Name:          p.Name,
		AppName:       s.appName,
		ActivationURL: s.links.ActivationURL(p.ActivationToken),
		ExpiresAt:     p.TokenExpiresAt,
	}
	return s.emails.Send(ctx, NewEmailRequest(domain.VerifyEmail, to, data, eventID))
}

func (s *UserEventService) OnActivated(ctx context.Context, eventID string, p events.UserActivatedPayload) error {
	to := Recipient{Address: p.Email, Name: p.Name}
	data := domain.AccountActivatedData{
		Name:        p.Name,
		AppName:     s.appName,
		LoginURL:    s.links.LoginURL(),
		ActivatedAt: p.ActivatedAt,
	}
	return s.emails.Send(ctx, NewEmailRequest(domain.AccountActivated, to, data, eventID))
}
