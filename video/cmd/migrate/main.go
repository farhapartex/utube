// Command migrate applies the embedded migrations of the video databases:
// migrate up|down|status [write|read]. Without a database, up and status run on both; down needs one.
package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/farhapartex/utube/pkg/logger"
	"github.com/farhapartex/utube/pkg/migrator"
	"github.com/farhapartex/utube/pkg/postgres"
	"github.com/farhapartex/utube/video/internal/config"
	"github.com/farhapartex/utube/video/migrations/read"
	"github.com/farhapartex/utube/video/migrations/write"
)

const usage = "usage: migrate up|down|status [write|read]"

var commands = map[string]func(*migrator.Migrator, context.Context) error{
	"up":     (*migrator.Migrator).Up,
	"down":   (*migrator.Migrator).Down,
	"status": (*migrator.Migrator).Status,
}

type database struct {
	name string
	cfg  postgres.Config
	fsys fs.FS
}

func main() {
	if err := run(); err != nil {
		slog.Error("migration terminated", "error", err)
		os.Exit(1)
	}
}

func run() error {
	if len(os.Args) < 2 || len(os.Args) > 3 {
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

	targets, err := selectDatabases(os.Args[1], os.Args[2:], []database{
		{name: "write", cfg: cfg.WriteDB, fsys: write.FS},
		{name: "read", cfg: cfg.ReadDB, fsys: read.FS},
	})
	if err != nil {
		return err
	}

	log := logger.New(cfg.App.LogLevel, cfg.App.IsProduction()).With("service", cfg.App.Name, "component", "migrate")
	slog.SetDefault(log)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	for _, d := range targets {
		if err := migrate(ctx, d, command, log.With("db", d.name)); err != nil {
			return fmt.Errorf("%s db: %w", d.name, err)
		}
	}
	return nil
}

// selectDatabases requires an explicit database for down, so one command never rolls back both.
func selectDatabases(command string, args []string, all []database) ([]database, error) {
	if len(args) == 0 {
		if command == "down" {
			return nil, errors.New("down needs a database: migrate down write|read")
		}
		return all, nil
	}
	for _, d := range all {
		if d.name == args[0] {
			return []database{d}, nil
		}
	}
	return nil, fmt.Errorf("unknown database %q, %s", args[0], usage)
}

func migrate(ctx context.Context, d database, command func(*migrator.Migrator, context.Context) error, log *slog.Logger) error {
	db, err := postgres.NewSQL(ctx, d.cfg)
	if err != nil {
		return err
	}
	defer db.Close()

	m, err := migrator.New(db, d.fsys, log)
	if errors.Is(err, migrator.ErrNoMigrations) {
		log.Info("no migration files found, nothing to do")
		return nil
	}
	if err != nil {
		return err
	}
	return command(m, ctx)
}
