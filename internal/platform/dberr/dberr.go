// Package dberr is the vocabulary a store implementation translates its driver
// errors into, so the domain reacts the same way whether sqlc or gorm runs.
package dberr

import "errors"

var (
	// ErrNotFound: the row asked for does not exist, or a write matched no row.
	ErrNotFound = errors.New("db: not found")
	// ErrConflict: a unique constraint refused the row.
	ErrConflict = errors.New("db: conflict")
)
