package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hungtrd/peanut/db"
	"github.com/hungtrd/peanut/internal/domain/user"
	"github.com/hungtrd/peanut/internal/store/gormstore"
	"github.com/hungtrd/peanut/internal/store/sqlcstore"
)

type Config struct {
	DSN        string
	Store      string // sqlc | gorm
	SessionKey string // client module
	AdminToken string // admin module
	SwaggerUI  bool   // serve the module's spec and Swagger UI; off in production
}

// App holds what both modules share: the pool and the domain services.
type App struct {
	pool  *pgxpool.Pool
	users *user.Service
	cfg   Config
	log   *slog.Logger
}

// Open connects to the database and wires the domain.
func Open(ctx context.Context, cfg Config, logger *slog.Logger) (*App, error) {
	pool, err := pgxpool.New(ctx, cfg.DSN)
	if err != nil {
		return nil, fmt.Errorf("open pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}
	app, err := New(pool, cfg, logger)
	if err != nil {
		pool.Close()
		return nil, err
	}
	return app, nil
}

// New wires the domain on an open pool. Tests use it with their own pool.
func New(pool *pgxpool.Pool, cfg Config, logger *slog.Logger) (*App, error) {
	store, err := newUserStore(pool, cfg.Store)
	if err != nil {
		return nil, err
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &App{pool: pool, users: user.New(store), cfg: cfg, log: logger}, nil
}

// ClientHandler is the client module's HTTP handler.
func (a *App) ClientHandler() http.Handler {
	auth := NewSessionAuth(a.cfg.SessionKey)
	return ClientHandler(ClientDeps{
		Common:   Common{Logger: a.log, SwaggerUI: a.cfg.SwaggerUI},
		Users:    a.users,
		Authn:    auth,
		Sessions: auth,
	})
}

// AdminHandler is the admin module's HTTP handler.
func (a *App) AdminHandler() http.Handler {
	return AdminHandler(AdminDeps{
		Common: Common{Logger: a.log, SwaggerUI: a.cfg.SwaggerUI},
		Users:  a.users,
		Roles:  a.users,
		Tokens: NewAdminToken(a.cfg.AdminToken),
	})
}

// Migrate applies the goose migrations.
func (a *App) Migrate(ctx context.Context) error { return db.Migrate(ctx, a.pool) }

// Close releases the database. Call it after the HTTP server has drained.
func (a *App) Close() { a.pool.Close() }

// Serve runs h on addr until ctx is done, then drains it. A listen failure
// (port taken) is returned, not lost in a goroutine.
func Serve(ctx context.Context, addr string, h http.Handler, logger *slog.Logger) error {
	srv := &http.Server{Addr: addr, Handler: h, ReadHeaderTimeout: 5 * time.Second}
	errc := make(chan error, 1)
	go func() { errc <- srv.ListenAndServe() }()
	logger.Info("listening", "addr", addr)

	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// newUserStore is the one place a store switch touches. A generated project
// keeps only the branch it was created with.
func newUserStore(pool *pgxpool.Pool, kind string) (user.Store, error) {
	switch kind {
	case "sqlc", "":
		return sqlcstore.New(pool, sqlcstore.UserRepos), nil
	case "gorm":
		gdb, err := gormstore.Open(pool)
		if err != nil {
			return nil, err
		}
		return gormstore.New(gdb, gormstore.UserRepos), nil
	default:
		return nil, fmt.Errorf("unknown store %q (want sqlc or gorm)", kind)
	}
}
