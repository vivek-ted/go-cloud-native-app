// Command migrate applies the embedded database migrations.
//
// Usage:
//
//	migrate [up|status]   (default: up)
//
// It runs separately from the server so that several server replicas never race
// to migrate; in Kubernetes it becomes a Job that runs before the rollout.
// There is deliberately no "down": rolling back the first migration drops the users table.
package main

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	_ "github.com/jackc/pgx/v5/stdlib" // registers the "pgx" database/sql driver
	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"

	"github.com/vivek-ted/go-cloud-native-app/bootstrap"
	"github.com/vivek-ted/go-cloud-native-app/internal/migrations"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	command := "up"
	if len(os.Args) > 1 {
		command = os.Args[1]
	}

	if err := run(logger, command); err != nil {
		logger.Error("migrate failed", "command", command, "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger, command string) error {
	databaseURL, err := bootstrap.LoadDatabaseURL(os.Getenv)
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer func() { _ = db.Close() }()

	// A Postgres advisory lock: if two migrate runs start at once, the second waits.
	locker, err := lock.NewPostgresSessionLocker()
	if err != nil {
		return fmt.Errorf("create migration lock: %w", err)
	}

	provider, err := goose.NewProvider(goose.DialectPostgres, db, migrations.FS, goose.WithSessionLocker(locker))
	if err != nil {
		return fmt.Errorf("create migration provider: %w", err)
	}
	defer func() { _ = provider.Close() }()

	switch command {
	case "up":
		return up(ctx, logger, provider)
	case "status":
		return status(ctx, logger, provider)
	default:
		return fmt.Errorf("unknown command %q: use up or status", command)
	}
}

func up(ctx context.Context, logger *slog.Logger, provider *goose.Provider) error {
	results, err := provider.Up(ctx)
	if err != nil {
		return fmt.Errorf("apply migrations: %w", err)
	}

	for _, result := range results {
		logger.Info("migration applied", "version", result.Source.Version, "file", result.Source.Path,
			"duration", result.Duration.String())
	}
	logger.Info("migrations up to date", "applied", len(results))
	return nil
}

func status(ctx context.Context, logger *slog.Logger, provider *goose.Provider) error {
	statuses, err := provider.Status(ctx)
	if err != nil {
		return fmt.Errorf("read migration status: %w", err)
	}

	for _, s := range statuses {
		logger.Info("migration", "version", s.Source.Version, "file", s.Source.Path,
			"state", string(s.State), "applied_at", s.AppliedAt)
	}
	return nil
}
