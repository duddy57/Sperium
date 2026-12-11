package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/duddy57/sperium/internal/plataform/config"
	"github.com/duddy57/sperium/internal/plataform/logs"
	"github.com/duddy57/sperium/internal/plataform/postgres"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		fmt.Fprintln(os.Stderr, "migrate: ", err)
		os.Exit(1)
	}
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "migrate:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	logger := logs.New("migrate") // configura e define slog.SetDefault
	slog.SetDefault(logger)

	slog.Info("running database migrations")

	applied, err := postgres.Migrate(
		ctx,
		config.String("MIGRATE_DATABASE_URL", "postgres://postgres:postgres@localhost:5432/identity?sslmode=disable"),
	)
	if err != nil {
		return err
	}

	if len(applied) == 0 {
		slog.Info("no pending migrations")
		return nil
	}

	slog.Info("migrations applied successfully", "count", len(applied), "files", applied)
	return nil
}
