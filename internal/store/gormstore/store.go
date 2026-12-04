// Package gormstore implements the domain ports on gorm. It opens gorm on the
// same pgx pool the rest of the app uses; the schema still comes from the goose
// migrations, never from AutoMigrate.
package gormstore

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/hungtrd/peanut/internal/platform/dberr"
)

// Open builds a *gorm.DB on pool. TranslateError makes gorm report unique
// violations as gorm.ErrDuplicatedKey.
func Open(pool *pgxpool.Pool) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.New(postgres.Config{Conn: stdlib.OpenDBFromPool(pool)}), &gorm.Config{
		TranslateError:         true,
		SkipDefaultTransaction: true,
		Logger:                 logger.Discard,
	})
	if err != nil {
		return nil, fmt.Errorf("open gorm: %w", err)
	}
	return db, nil
}

// Store has the same shape as sqlcstore.Store: one per domain, R built from
// the *gorm.DB of the current transaction or of the pool.
type Store[R any] struct {
	db    *gorm.DB
	build func(db *gorm.DB) R
	repos R
}

func New[R any](db *gorm.DB, build func(db *gorm.DB) R) *Store[R] {
	return &Store[R]{db: db, build: build, repos: build(db)}
}

func (s *Store[R]) Repos() R { return s.repos }

// WithTx commits when fn returns nil and rolls back on an error or a panic.
func (s *Store[R]) WithTx(ctx context.Context, fn func(tx R) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(s.build(tx))
	})
}

func translate(op string, err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return fmt.Errorf("%s: %w", op, dberr.ErrNotFound)
	}
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return fmt.Errorf("%s: %w", op, dberr.ErrConflict)
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return fmt.Errorf("%s: %w: %s", op, dberr.ErrConflict, pgErr.ConstraintName)
	}
	return fmt.Errorf("%s: %w", op, err)
}
