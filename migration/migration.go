package migration

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"

	"github.com/pressly/goose/v3"
)

type Direction string

const (
	Up   Direction = "up"
	Down Direction = "down"
)

type Options struct {
	Driver    string
	Source    string
	Directory string
	Table     string
	Verbose   bool
}

type dependencies struct {
	open  func(string, string) (*sql.DB, error)
	run   func(context.Context, string, *sql.DB, string, ...string) error
	close func(*sql.DB) error
}

var defaultDependencies = dependencies{
	open:  goose.OpenDBWithDriver,
	run:   goose.RunContext,
	close: func(db *sql.DB) error { return db.Close() },
}

func Run(ctx context.Context, direction Direction, opts Options, logger *slog.Logger) error {
	return run(ctx, direction, opts, logger, defaultDependencies)
}

func run(ctx context.Context, direction Direction, opts Options, logger *slog.Logger, deps dependencies) (runErr error) {
	if direction != Up && direction != Down {
		return fmt.Errorf("migration: unsupported direction %q", direction)
	}
	if opts.Directory == "" {
		opts.Directory = "./db/migration"
	}
	if opts.Table == "" {
		opts.Table = goose.DefaultTablename
	}
	if logger == nil {
		logger = slog.Default()
	}

	goose.SetVerbose(opts.Verbose)
	goose.SetTableName(opts.Table)
	db, err := deps.open(opts.Driver, opts.Source)
	if err != nil {
		return fmt.Errorf("migration: open %s database: %w", opts.Driver, err)
	}
	defer func() {
		if err := deps.close(db); err != nil {
			logger.Error("migration: close database", "error", err)
			runErr = errors.Join(runErr, fmt.Errorf("migration: close database: %w", err))
		}
	}()

	if err := deps.run(ctx, string(direction), db, opts.Directory); err != nil {
		return fmt.Errorf("migration: run %s: %w", direction, err)
	}
	return nil
}
