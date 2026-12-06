package user

import (
	"context"

	"github.com/google/uuid"
)

// Repos is everything the user domain reads and writes. A store hands the
// same set inside and outside a transaction, so code reads the same in both.
type Repos interface {
	Users() UserRepo
}

// UserRepo is implemented by internal/store/sqlcstore and gormstore. Errors
// are dberr.ErrNotFound and dberr.ErrConflict, or anything else for a fault.
type UserRepo interface {
	Insert(ctx context.Context, u NewUser) (User, error)
	GetByPublicID(ctx context.Context, id uuid.UUID) (User, error)
	List(ctx context.Context, limit, offset int32) ([]User, error)
	Count(ctx context.Context) (int64, error)
	DeleteByPublicID(ctx context.Context, id uuid.UUID) error
	// RoleIDsByCodes returns the ids of the codes that exist, keyed by code.
	RoleIDsByCodes(ctx context.Context, codes []string) (map[string]int64, error)
	AddRole(ctx context.Context, userID, roleID int64) error
	// ClearRoles removes every role of the user; none is not an error.
	ClearRoles(ctx context.Context, userID int64) error
	RoleCodes(ctx context.Context, userID int64) ([]string, error)
	// ListRoles returns the role catalogue in code order.
	ListRoles(ctx context.Context) ([]Role, error)
}

// Store opens transactions. The callback receives the transaction's Repos,
// so whether a call is inside a transaction shows in the code that makes it.
type Store interface {
	Repos() Repos
	WithTx(ctx context.Context, fn func(tx Repos) error) error
}
