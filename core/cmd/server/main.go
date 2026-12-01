package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/farhapartex/utube/core/docs"
	"github.com/farhapartex/utube/core/internal/config"
	"github.com/farhapartex/utube/core/internal/handler"
	"github.com/farhapartex/utube/core/internal/service"
	"github.com/farhapartex/utube/pkg/closer"
	"github.com/farhapartex/utube/pkg/events"
	"github.com/farhapartex/utube/pkg/health"
	"github.com/farhapartex/utube/pkg/httpserver"
	"github.com/farhapartex/utube/pkg/kafka"
	"github.com/farhapartex/utube/pkg/logger"
	"github.com/farhapartex/utube/pkg/postgres"
	"github.com/farhapartex/utube/pkg/redis"
)

const (
	startupTimeout   = 10 * time.Second
	readinessTimeout = 2 * time.Second
)

// @title			U-tube Core API
// @version		1.0
// @description	Core service of the U-tube video sharing platform.
// @BasePath		/api/v1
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

	db, err := postgres.NewGORM(startupCtx, cfg.Postgres, log)
	if err != nil {
		return err
	}
	defer closer.Close(log, "postgres", func() error { return postgres.Close(db) })

	rdb, err := redis.New(startupCtx, cfg.Redis)
	if err != nil {
		return err
	}
	defer closer.Close(log, "redis", rdb.Close)

	producer, err := kafka.NewProducer(startupCtx, cfg.Kafka)
	if err != nil {
		return err
	}
	defer closer.Close(log, "kafka", producer.Close)

	publisher := events.NewPublisher(producer, cfg.App.Name)
	notificationService := service.NewNotificationService(publisher)

	healthHandler := health.NewHandler(log, readinessTimeout, map[string]health.CheckFunc{
		"postgres": func(ctx context.Context) error { return postgres.Ping(ctx, db) },
		"redis":    func(ctx context.Context) error { return rdb.Ping(ctx).Err() },
		"kafka":    producer.Ping,
	})

	server, err := httpserver.New(httpserver.Config{
		HTTP:       cfg.HTTP,
		CORS:       cfg.CORS,
		Swagger:    cfg.Swagger,
		Production: cfg.App.IsProduction(),
	}, log,
		healthHandler,
		handler.NewNotificationHandler(notificationService, log),
	)
	if err != nil {
		return err
	}

	return server.Run(ctx)
}
