// Package policy is the route policy as data, keyed by operation id (the Go
// method name of the strict interface, e.g. AdminUsersSetRoles) rather than by
// a router pattern, so it does not change with the framework.
package policy

import (
	"context"

	"github.com/hungtrd/peanut/internal/appctx"
	"github.com/hungtrd/peanut/internal/transport/http/httpx"
	"github.com/hungtrd/peanut/pkg/apperr"
)

type Rule int

const (
	// Public needs no principal.
	Public Rule = iota + 1
	// Authenticated needs a principal: the session cookie on the client
	// module, the admin bearer token on the admin module.
	Authenticated
)

// Client classifies every operation of tsp/client.
var Client = map[string]Rule{
	"UsersCreate": Public,
	"UsersGet":    Public,
	"UsersAvatar": Public,
	"AuthLogin":   Public,
	"AuthMe":      Authenticated,
}

// Admin classifies every operation of tsp/admin.
var Admin = map[string]Rule{
	"AdminUsersList":     Authenticated,
	"AdminUsersGet":      Authenticated,
	"AdminUsersDelete":   Authenticated,
	"AdminUsersSetRoles": Authenticated,
	"AdminRolesList":     Authenticated,
}

// Hook enforces rules. An operation with no rule is refused: forgetting to
// classify it must not open it.
func Hook(rules map[string]Rule) httpx.OpHook {
	return func(ctx context.Context, op string, _ any) error {
		switch rules[op] {
		case Public:
			return nil
		case Authenticated:
			if _, ok := appctx.PrincipalFrom(ctx); !ok {
				return apperr.Unauthorized("authentication required")
			}
			return nil
		default:
			return apperr.Forbidden("operation is not classified")
		}
	}
}
