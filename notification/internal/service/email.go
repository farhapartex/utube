package service

import (
	"context"
	"fmt"

	"github.com/farhapartex/utube/notification/internal/domain"
	"github.com/farhapartex/utube/notification/internal/email"
	"github.com/farhapartex/utube/notification/internal/render"
)

type TemplateStore interface {
	FindByKey(ctx context.Context, key string) (*domain.EmailTemplate, error)
}

type TemplateRenderer interface {
	Render(tpl domain.EmailTemplate, data any) (render.Result, error)
}

type EmailQueue interface {
	Enqueue(ctx context.Context, msg email.Message) error
}

type Recipient struct {
	Address string
	Name    string
}

// EmailRequest can only be built with NewEmailRequest, which guarantees the data matches the template.
type EmailRequest struct {
	templateKey   string
	to            Recipient
	data          any
	sourceEventID string
}

func NewEmailRequest[T any](spec domain.TemplateSpec[T], to Recipient, data T, sourceEventID string) EmailRequest {
	return EmailRequest{templateKey: spec.Key, to: to, data: data, sourceEventID: sourceEventID}
}

// EmailService turns a template and data into a rendered email and queues it for delivery.
type EmailService struct {
	templates TemplateStore
	renderer  TemplateRenderer
	queue     EmailQueue
}

func NewEmailService(templates TemplateStore, renderer TemplateRenderer, queue EmailQueue) *EmailService {
	return &EmailService{templates: templates, renderer: renderer, queue: queue}
}

func (s *EmailService) Send(ctx context.Context, req EmailRequest) error {
	tpl, err := s.templates.FindByKey(ctx, req.templateKey)
	if err != nil {
		return err
	}

	rendered, err := s.renderer.Render(*tpl, req.data)
	if err != nil {
		return err
	}

	err = s.queue.Enqueue(ctx, email.Message{
		ToAddress:     req.to.Address,
		ToName:        req.to.Name,
		Subject:       rendered.Subject,
		HTMLBody:      rendered.HTMLBody,
		TextBody:      rendered.TextBody,
		TemplateKey:   req.templateKey,
		SourceEventID: req.sourceEventID,
	})
	if err != nil {
		return fmt.Errorf("email service: enqueue %s: %w", req.templateKey, err)
	}
	return nil
}
