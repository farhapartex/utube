package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/farhapartex/utube/core/internal/config"
	"github.com/farhapartex/utube/core/internal/handler"
	"github.com/farhapartex/utube/core/internal/server"
	"github.com/farhapartex/utube/core/pkg/cache"
	"github.com/farhapartex/utube/core/pkg/database"
	"github.com/farhapartex/utube/core/pkg/logger"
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

	log := logger.New(cfg.App.LogLevel, cfg.IsProduction()).With("service", cfg.App.Name)
	slog.SetDefault(log)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	startupCtx, cancelStartup := context.WithTimeout(ctx, startupTimeout)
	defer cancelStartup()

	db, err := database.NewPostgres(startupCtx, cfg.Postgres, log)
	if err != nil {
		return err
	}
	defer closeWithLog(log, "postgres", func() error { return database.Close(db) })

	rdb, err := cache.NewRedis(startupCtx, cfg.Redis)
	if err != nil {
		return err
	}
	defer closeWithLog(log, "redis", rdb.Close)

	healthHandler := handler.NewHealthHandler(log, readinessTimeout, map[string]handler.CheckFunc{
		"postgres": func(ctx context.Context) error { return database.Ping(ctx, db) },
		"redis":    func(ctx context.Context) error { return rdb.Ping(ctx).Err() },
	})

	httpServer, err := server.NewHTTPServer(cfg, log, healthHandler)
	if err != nil {
		return err
	}

	errCh := make(chan error, 1)

	go func() {
		errCh <- httpServer.Start()
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.HTTP.ShutdownTimeout)
	defer cancel()

	return httpServer.Shutdown(shutdownCtx)
}

func closeWithLog(log *slog.Logger, name string, closeFn func() error) {
	if err := closeFn(); err != nil {
		log.Error("failed to close resource", "resource", name, "error", err)
	}
}
