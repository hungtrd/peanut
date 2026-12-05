// Command client serves the client module (tsp/client) with the framework
// chosen at build time (-tags echo / -tags gin / neither) and the store
// chosen by STORE.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/hungtrd/peanut/internal/bootstrap"
	"github.com/hungtrd/peanut/internal/transport/http/server"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil)).With("module", "client")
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
		SessionKey: env("SESSION_KEY", "dev-only-session-key"),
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
	return bootstrap.Serve(ctx, env("ADDR", ":8080"), app.ClientHandler(), logger)
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
