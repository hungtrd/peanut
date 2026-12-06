// Package bootstrap is the composition root. It is the only package that
// picks the store implementation and assembles the HTTP stack of each module.
package bootstrap

import (
	"log/slog"
	"net/http"

	"github.com/hungtrd/peanut/internal/transport/http/docs"
	"github.com/hungtrd/peanut/internal/transport/http/handler/admin"
	"github.com/hungtrd/peanut/internal/transport/http/handler/client"
	"github.com/hungtrd/peanut/internal/transport/http/httpx"
	"github.com/hungtrd/peanut/internal/transport/http/middleware"
	"github.com/hungtrd/peanut/internal/transport/http/policy"
	"github.com/hungtrd/peanut/internal/transport/http/server"
)

const SessionCookieName = "sid"

// Common is what both modules' stacks take.
type Common struct {
	Logger       *slog.Logger
	MaxBodyBytes int64
	// SwaggerUI serves the module's own spec at /openapi/<module>.yaml and
	// the Swagger UI at /swagger-ui/. Off in production.
	SwaggerUI bool
}

type ClientDeps struct {
	Common
	Users        client.UserService
	Authn        client.Authenticator
	Sessions     middleware.PrincipalResolver
	SecureCookie bool
}

type AdminDeps struct {
	Common
	Users  admin.UserService
	Roles  admin.RoleService
	Tokens middleware.PrincipalResolver
}

// ClientHandler assembles the client module: session cookie authentication.
func ClientHandler(d ClientDeps) http.Handler {
	return server.NewClient(server.ClientDeps{
		Stack: stack(d.Common, "client.yaml", policy.Client, middleware.Authenticate(SessionCookieName, d.Sessions)),
		Users: client.NewUsers(d.Users),
		Auth:  client.NewAuth(d.Authn, client.SessionCookie{Name: SessionCookieName, Secure: d.SecureCookie}),
	})
}

// AdminHandler assembles the admin module: bearer token authentication.
func AdminHandler(d AdminDeps) http.Handler {
	return server.NewAdmin(server.AdminDeps{
		Stack: stack(d.Common, "admin.yaml", policy.Admin, middleware.AuthenticateBearer(d.Tokens)),
		Users: admin.NewUsers(d.Users),
		Roles: admin.NewRoles(d.Roles),
	})
}

// stack is the same for every module but for the policy and the way a
// caller authenticates. The order is the contract: RequestContext first so
// every log line has a request id, Logging outside Recovery so a panic still
// gets its access line with status 500. The docs, when on, sit innermost:
// they get the request id and the access log, not the strict server or the
// policy.
func stack(c Common, spec string, rules map[string]policy.Rule, authenticate middleware.Middleware) server.Stack {
	if c.MaxBodyBytes <= 0 {
		c.MaxBodyBytes = 1 << 20
	}
	if c.Logger == nil {
		c.Logger = slog.Default()
	}
	mws := []middleware.Middleware{
		middleware.RequestContext,
		middleware.Logging(c.Logger),
		middleware.Recovery,
		middleware.BodyLimit(c.MaxBodyBytes),
		middleware.RequireContentType,
		authenticate,
	}
	if c.SwaggerUI {
		serveDocs, err := docs.Middleware(spec)
		if err != nil {
			// The spec is embedded at build time: missing is a build mistake.
			panic(err)
		}
		mws = append(mws, serveDocs)
	}
	return server.Stack{
		Hooks:      []httpx.OpHook{policy.Hook(rules), httpx.Validate},
		Middleware: mws,
	}
}
