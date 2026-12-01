// Command migrate applies the embedded versioned migrations: migrate up|down|status.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/farhapartex/utube/core/internal/config"
	"github.com/farhapartex/utube/core/internal/migrator"
	"github.com/farhapartex/utube/core/migrations"
	"github.com/farhapartex/utube/pkg/logger"
	"github.com/farhapartex/utube/pkg/postgres"
)

const usage = "usage: migrate up|down|status"

var commands = map[string]func(*migrator.Migrator, context.Context) error{
	"up":     (*migrator.Migrator).Up,
	"down":   (*migrator.Migrator).Down,
	"status": (*migrator.Migrator).Status,
}

func main() {
	if err := run(); err != nil {
		slog.Error("migration terminated", "error", err)
		os.Exit(1)
	}
}

func run() error {
	if len(os.Args) != 2 {
		return errors.New(usage)
	}
	command, ok := commands[os.Args[1]]
	if !ok {
		return fmt.Errorf("unknown command %q, %s", os.Args[1], usage)
	}

	cfg, err := config.LoadMigration()
	if err != nil {
		return err
	}

	log := logger.New(cfg.App.LogLevel, cfg.App.IsProduction()).With("service", cfg.App.Name, "component", "migrate")
	slog.SetDefault(log)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	db, err := postgres.NewSQL(ctx, cfg.Postgres)
	if err != nil {
		return err
	}
	defer db.Close()

	m, err := migrator.New(db, migrations.FS, log)
	if errors.Is(err, migrator.ErrNoMigrations) {
		log.Info("no migration files found, nothing to do")
		return nil
	}
	if err != nil {
		return err
	}

	return command(m, ctx)
}
