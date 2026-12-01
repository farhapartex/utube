package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/farhapartex/utube/notification/internal/config"
	"github.com/farhapartex/utube/pkg/closer"
	"github.com/farhapartex/utube/pkg/health"
	"github.com/farhapartex/utube/pkg/httpserver"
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

	healthHandler := health.NewHandler(log, readinessTimeout, map[string]health.CheckFunc{
		"mongo": func(ctx context.Context) error { return mongo.Ping(ctx, db) },
	})

	server, err := httpserver.New(httpserver.Config{
		HTTP:       cfg.HTTP,
		CORS:       cfg.CORS,
		Production: cfg.App.IsProduction(),
	}, log, healthHandler)
	if err != nil {
		return err
	}

	return server.Run(ctx)
}
