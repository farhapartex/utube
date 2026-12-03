// Package migrator applies the goose migrations a service embeds in its binary.
package migrator

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"

	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"
)

// ErrNoMigrations is returned when the migrations directory has no versioned files yet.
var ErrNoMigrations = goose.ErrNoMigrations

type Migrator struct {
	provider *goose.Provider
	log      *slog.Logger
}

func New(db *sql.DB, fsys fs.FS, log *slog.Logger) (*Migrator, error) {
	// the advisory lock lets only one runner migrate when several start at once
	locker, err := lock.NewPostgresSessionLocker()
	if err != nil {
		return nil, fmt.Errorf("migrator: session locker: %w", err)
	}

	provider, err := goose.NewProvider(goose.DialectPostgres, db, fsys, goose.WithSessionLocker(locker))
	if err != nil {
		if errors.Is(err, goose.ErrNoMigrations) {
			return nil, ErrNoMigrations
		}
		return nil, fmt.Errorf("migrator: provider: %w", err)
	}

	return &Migrator{provider: provider, log: log}, nil
}

func (m *Migrator) Up(ctx context.Context) error {
	results, err := m.provider.Up(ctx)
	m.logResults(results)
	if err != nil {
		return fmt.Errorf("migrator: up: %w", err)
	}
	if len(results) == 0 {
		m.log.Info("no pending migrations")
	}
	return nil
}

func (m *Migrator) Down(ctx context.Context) error {
	result, err := m.provider.Down(ctx)
	if result != nil {
		m.logResults([]*goose.MigrationResult{result})
	}
	if err != nil {
		return fmt.Errorf("migrator: down: %w", err)
	}
	return nil
}

func (m *Migrator) Status(ctx context.Context) error {
	statuses, err := m.provider.Status(ctx)
	if err != nil {
		return fmt.Errorf("migrator: status: %w", err)
	}
	for _, s := range statuses {
		attrs := []any{"version", s.Source.Version, "file", s.Source.Path, "state", s.State}
		if s.State == goose.StateApplied {
			attrs = append(attrs, "applied_at", s.AppliedAt)
		}
		m.log.Info("migration", attrs...)
	}
	return nil
}

func (m *Migrator) logResults(results []*goose.MigrationResult) {
	for _, r := range results {
		attrs := []any{"version", r.Source.Version, "file", r.Source.Path, "direction", r.Direction, "duration", r.Duration}
		if r.Error != nil {
			m.log.Error("migration failed", append(attrs, "error", r.Error)...)
			continue
		}
		m.log.Info("migration applied", attrs...)
	}
}
