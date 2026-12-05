// Package server is the only package that knows the HTTP framework. Exactly
// one of std.go, echo.go, gin.go is compiled (build tags echo, gin, or
// neither), matching the generator gen/api was produced with. A project keeps
// one of them and deletes the others when it is created.
//
// Each framework file builds the engine once (newRouter) and has one mount
// function per module (mountClient, mountAdmin) with one block per tag.
package server

import (
	"context"
	"net/http"

	adminroles "github.com/hungtrd/peanut/gen/api/admin/roles"
	adminusers "github.com/hungtrd/peanut/gen/api/admin/users"
	clientauth "github.com/hungtrd/peanut/gen/api/client/auth"
	clientusers "github.com/hungtrd/peanut/gen/api/client/users"
	"github.com/hungtrd/peanut/internal/appctx"
	"github.com/hungtrd/peanut/internal/transport/http/httpx"
	"github.com/hungtrd/peanut/internal/transport/http/middleware"
	"github.com/hungtrd/peanut/pkg/apperr"
)

// Stack is what every module shares around its routes.
type Stack struct {
	// Hooks run before every operation, in order (policy, then validation).
	Hooks []httpx.OpHook
	// Middleware wraps the framework's handler, outermost first.
	Middleware []middleware.Middleware
}

// ClientDeps is the client module (tsp/client).
type ClientDeps struct {
	Stack
	Users clientusers.StrictServerInterface
	Auth  clientauth.StrictServerInterface
}

// AdminDeps is the admin module (tsp/admin).
type AdminDeps struct {
	Stack
	Users adminusers.StrictServerInterface
	Roles adminroles.StrictServerInterface
}

// NewClient builds the client module's handler on the compiled-in framework.
func NewClient(d ClientDeps) http.Handler {
	hooks := withRecord(d.Hooks)
	return middleware.Chain(newRouter(func(r router) { mountClient(r, d, hooks) }), d.Middleware...)
}

// NewAdmin builds the admin module's handler on the compiled-in framework.
func NewAdmin(d AdminDeps) http.Handler {
	hooks := withRecord(d.Hooks)
	return middleware.Chain(newRouter(func(r router) { mountAdmin(r, d, hooks) }), d.Middleware...)
}

func withRecord(hooks []httpx.OpHook) []httpx.OpHook {
	return append([]httpx.OpHook{recordOperation}, hooks...)
}

// recordOperation hands the operation id to the access log, which runs
// outside the framework and cannot ask the router.
func recordOperation(ctx context.Context, op string, _ any) error {
	if info := appctx.Info(ctx); info != nil {
		info.OperationID = op
	}
	return nil
}

func runHooks(ctx context.Context, hooks []httpx.OpHook, op string, req any) error {
	for _, h := range hooks {
		if err := h(ctx, op, req); err != nil {
			return err
		}
	}
	return nil
}

func notFound(w http.ResponseWriter, r *http.Request) {
	httpx.WriteError(w, r, apperr.NotFound("route"))
}
