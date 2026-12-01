package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/farhapartex/utube/notification/internal/config"
	"github.com/farhapartex/utube/pkg/health"
	"github.com/farhapartex/utube/pkg/httpserver"
	"github.com/farhapartex/utube/pkg/logger"
)

const readinessTimeout = 2 * time.Second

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

	// readiness checks are added here as dependencies (mongo, kafka) are wired in
	healthHandler := health.NewHandler(log, readinessTimeout, nil)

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
