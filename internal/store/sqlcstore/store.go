// Package sqlcstore implements the domain ports on sqlc-generated queries over
// a pgx pool. Only this package and gen/sqlc know sqlc exists.
package sqlcstore

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hungtrd/peanut/gen/sqlc"
	"github.com/hungtrd/peanut/internal/platform/dberr"
)

// Store gives a domain its repository set R, outside or inside a transaction.
// One Store per domain; each builds R from the same pool, so a domain's
// Store interface (Repos() R, WithTx(func(R) error)) is met without the store
// knowing the domain.
type Store[R any] struct {
	pool  *pgxpool.Pool
	build func(q *sqlc.Queries) R
	repos R
}

func New[R any](pool *pgxpool.Pool, build func(q *sqlc.Queries) R) *Store[R] {
	return &Store[R]{pool: pool, build: build, repos: build(sqlc.New(pool))}
}

func (s *Store[R]) Repos() R { return s.repos }

// WithTx commits when fn returns nil and rolls back on an error or a panic.
func (s *Store[R]) WithTx(ctx context.Context, fn func(tx R) error) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		return fn(s.build(sqlc.New(tx)))
	})
}

// translate maps pgx errors onto the dberr vocabulary the domain checks.
func translate(op string, err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("%s: %w", op, dberr.ErrNotFound)
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return fmt.Errorf("%s: %w: %s", op, dberr.ErrConflict, pgErr.ConstraintName)
	}
	return fmt.Errorf("%s: %w", op, err)
}
