package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/farhapartex/utube/pkg/accesstoken"
	"github.com/farhapartex/utube/pkg/auth"
	"github.com/farhapartex/utube/pkg/closer"
	"github.com/farhapartex/utube/pkg/health"
	"github.com/farhapartex/utube/pkg/httpserver"
	"github.com/farhapartex/utube/pkg/logger"
	"github.com/farhapartex/utube/pkg/postgres"
	"github.com/farhapartex/utube/video/internal/config"
	"github.com/farhapartex/utube/video/internal/handler"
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

	writeDB, err := postgres.NewGORM(startupCtx, cfg.WriteDB, log.With("db", "write"))
	if err != nil {
		return err
	}
	defer closer.Close(log, "postgres write", func() error { return postgres.Close(writeDB) })

	readDB, err := postgres.NewGORM(startupCtx, cfg.ReadDB, log.With("db", "read"))
	if err != nil {
		return err
	}
	defer closer.Close(log, "postgres read", func() error { return postgres.Close(readDB) })

	// core may start after video, so a failed first fetch is retried when the first token arrives
	keys := accesstoken.NewRemoteKeySet(cfg.JWKS, log)
	if err := keys.Refresh(startupCtx); err != nil {
		log.Warn("core signing keys not loaded yet, will retry on demand", "error", err)
	}
	requireAuth := auth.Required(accesstoken.NewKeySetVerifier(keys, cfg.AccessToken))

	healthHandler := health.NewHandler(log, readinessTimeout, map[string]health.CheckFunc{
		"postgres_write": func(ctx context.Context) error { return postgres.Ping(ctx, writeDB) },
		"postgres_read":  func(ctx context.Context) error { return postgres.Ping(ctx, readDB) },
	})

	server, err := httpserver.New(httpserver.Config{
		HTTP:       cfg.HTTP,
		CORS:       cfg.CORS,
		Production: cfg.App.IsProduction(),
		Health:     healthHandler,
	}, log,
		handler.NewWhoAmIHandler(requireAuth),
	)
	if err != nil {
		return err
	}

	return server.Run(ctx)
}
