package service

import (
	"context"

	"github.com/farhapartex/utube/notification/internal/domain"
	"github.com/farhapartex/utube/pkg/events"
)

type EmailSender interface {
	Send(ctx context.Context, req EmailRequest) error
}

// UserEventService decides which notifications a user event produces.
type UserEventService struct {
	emails  EmailSender
	appName string
}

func NewUserEventService(emails EmailSender, appName string) *UserEventService {
	return &UserEventService{emails: emails, appName: appName}
}

func (s *UserEventService) OnSignup(ctx context.Context, eventID string, p events.UserSignupPayload) error {
	return s.emails.Send(ctx, EmailRequest{
		TemplateKey:   domain.TemplateAccountRegistered,
		ToAddress:     p.Email,
		ToName:        p.Name,
		SourceEventID: eventID,
		Data: domain.AccountRegisteredData{
			Name:     p.Name,
			Email:    p.Email,
			AppName:  s.appName,
			JoinedAt: p.SignedUpAt,
		},
	})
}
