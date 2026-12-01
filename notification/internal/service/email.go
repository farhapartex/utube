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

type EmailRequest struct {
	TemplateKey   string
	ToAddress     string
	ToName        string
	Data          any
	SourceEventID string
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
	tpl, err := s.templates.FindByKey(ctx, req.TemplateKey)
	if err != nil {
		return err
	}

	rendered, err := s.renderer.Render(*tpl, req.Data)
	if err != nil {
		return err
	}

	err = s.queue.Enqueue(ctx, email.Message{
		ToAddress:     req.ToAddress,
		ToName:        req.ToName,
		Subject:       rendered.Subject,
		HTMLBody:      rendered.HTMLBody,
		TextBody:      rendered.TextBody,
		TemplateKey:   req.TemplateKey,
		SourceEventID: req.SourceEventID,
	})
	if err != nil {
		return fmt.Errorf("email service: enqueue %s: %w", req.TemplateKey, err)
	}
	return nil
}
