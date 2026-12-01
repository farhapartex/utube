package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/farhapartex/utube/notification/internal/config"
	"github.com/farhapartex/utube/notification/internal/consumer"
	"github.com/farhapartex/utube/notification/internal/email"
	"github.com/farhapartex/utube/notification/internal/links"
	"github.com/farhapartex/utube/notification/internal/render"
	"github.com/farhapartex/utube/notification/internal/repository"
	"github.com/farhapartex/utube/notification/internal/seed"
	"github.com/farhapartex/utube/notification/internal/service"
	"github.com/farhapartex/utube/pkg/closer"
	"github.com/farhapartex/utube/pkg/events"
	"github.com/farhapartex/utube/pkg/health"
	"github.com/farhapartex/utube/pkg/httpserver"
	"github.com/farhapartex/utube/pkg/kafka"
	"github.com/farhapartex/utube/pkg/logger"
	"github.com/farhapartex/utube/pkg/mongo"
)

const (
	startupTimeout   = 10 * time.Second
	readinessTimeout = 2 * time.Second
)

func main() {
	if err := run(); err != nil {
		slog.Error("application terminated", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	log := logger.New(cfg.App.LogLevel, cfg.App.IsProduction()).With("service", cfg.App.Name)
	slog.SetDefault(log)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	startupCtx, cancelStartup := context.WithTimeout(ctx, startupTimeout)
	defer cancelStartup()

	db, err := mongo.New(startupCtx, cfg.Mongo)
	if err != nil {
		return err
	}
	defer closer.Close(log, "mongo", func() error { return mongo.Close(db) })

	templates := repository.NewEmailTemplateRepository(db)
	if err := seedTemplates(startupCtx, templates, log); err != nil {
		return err
	}

	producer, err := kafka.NewProducer(startupCtx, cfg.Kafka.Config)
	if err != nil {
		return err
	}
	defer closer.Close(log, "kafka producer", producer.Close)
	publisher := events.NewPublisher(producer, cfg.App.Name)

	emailService := service.NewEmailService(templates, render.NewRenderer(), email.NewQueue(publisher))
	linkBuilder, err := links.NewBuilder(cfg.Email.UIBaseURL)
	if err != nil {
		return err
	}
	userEvents := service.NewUserEventService(emailService, linkBuilder, cfg.Email.BrandName)

	eventConsumer, err := kafka.NewConsumer(startupCtx, kafka.ConsumerConfig{
		Config: cfg.Kafka.Config,
		Group:  cfg.Kafka.EventsGroup,
		Topics: []string{events.TopicNotifications},
	}, consumer.NewEventHandler(userEvents, log).Handle, log)
	if err != nil {
		return err
	}
	defer closer.Close(log, "kafka events consumer", eventConsumer.Close)

	smtpSender, err := email.NewSMTPSender(cfg.SMTP)
	if err != nil {
		return err
	}
	dispatcher := consumer.NewEmailDispatcher(smtpSender, publisher, consumer.RetryPolicy{
		MaxAttempts: cfg.Email.MaxAttempts,
		Backoff:     cfg.Email.RetryBackoff,
	}, log)

	emailConsumer, err := kafka.NewConsumer(startupCtx, kafka.ConsumerConfig{
		Config: cfg.Kafka.Config,
		Group:  cfg.Kafka.EmailGroup,
		Topics: []string{email.TopicSend},
	}, dispatcher.Handle, log)
	if err != nil {
		return err
	}
	defer closer.Close(log, "kafka email consumer", emailConsumer.Close)

	healthHandler := health.NewHandler(log, readinessTimeout, map[string]health.CheckFunc{
		"mongo": func(ctx context.Context) error { return mongo.Ping(ctx, db) },
		"kafka": producer.Ping,
	})

	server, err := httpserver.New(httpserver.Config{
		HTTP:       cfg.HTTP,
		CORS:       cfg.CORS,
		Production: cfg.App.IsProduction(),
		Health:     healthHandler,
	}, log)
	if err != nil {
		return err
	}

	// all components run together; if one fails, the others are stopped too
	group, groupCtx := errgroup.WithContext(ctx)
	group.Go(func() error { return server.Run(groupCtx) })
	group.Go(func() error { return eventConsumer.Run(groupCtx) })
	group.Go(func() error { return emailConsumer.Run(groupCtx) })

	return group.Wait()
}

func seedTemplates(ctx context.Context, repo *repository.EmailTemplateRepository, log *slog.Logger) error {
	if err := repo.EnsureIndexes(ctx); err != nil {
		return err
	}

	defaults, err := seed.EmailTemplates()
	if err != nil {
		return err
	}

	for _, tpl := range defaults {
		inserted, err := repo.InsertIfMissing(ctx, tpl)
		if err != nil {
			return err
		}
		if inserted {
			log.Info("default email template inserted", "key", tpl.Key)
		}
	}
	return nil
}
