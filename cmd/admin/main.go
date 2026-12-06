// Command admin serves the admin module (tsp/admin) on its own listener, so
// it can be deployed and exposed apart from the client API. Every request
// needs "Authorization: Bearer $ADMIN_TOKEN".
package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/hungtrd/peanut/internal/bootstrap"
	"github.com/hungtrd/peanut/internal/transport/http/server"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil)).With("module", "admin")
	slog.SetDefault(logger)
	if err := run(logger); err != nil {
		logger.Error("exit", "err", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg := bootstrap.Config{
		DSN:   env("DATABASE_URL", "postgres://peanut:peanut@localhost:5432/peanut?sslmode=disable"),
		Store: env("STORE", "sqlc"),
		// On by default for development. Set SWAGGER_UI=0 in production.
		SwaggerUI:  env("SWAGGER_UI", "1") == "1",
		AdminToken: os.Getenv("ADMIN_TOKEN"),
	}
	// No default: an admin API must never start with a guessable token.
	if len(cfg.AdminToken) < 16 {
		return errors.New("ADMIN_TOKEN must be set to at least 16 characters")
	}
	app, err := bootstrap.Open(ctx, cfg, logger)
	if err != nil {
		return err
	}
	defer app.Close() // after Serve has drained the server

	if os.Getenv("MIGRATE") == "1" {
		if err := app.Migrate(ctx); err != nil {
			return err
		}
	}
	logger.Info("starting", "framework", server.Framework, "store", cfg.Store, "swagger_ui", cfg.SwaggerUI)
	return bootstrap.Serve(ctx, env("ADDR", ":8081"), app.AdminHandler(), logger)
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
