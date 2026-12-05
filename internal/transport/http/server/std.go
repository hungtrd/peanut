//go:build !echo && !gin

package server

import (
	"context"
	"net/http"

	adminroles "github.com/hungtrd/peanut/gen/api/admin/roles"
	adminusers "github.com/hungtrd/peanut/gen/api/admin/users"
	clientauth "github.com/hungtrd/peanut/gen/api/client/auth"
	clientusers "github.com/hungtrd/peanut/gen/api/client/users"
	"github.com/hungtrd/peanut/internal/transport/http/httpx"
)

// Framework names the adapter compiled in.
const Framework = "std"

type router = *http.ServeMux

func newRouter(mount func(router)) http.Handler {
	mux := http.NewServeMux()
	mount(mux)
	// Without a catch-all, ServeMux answers unknown routes in plain text.
	mux.HandleFunc("/", notFound)
	return mux
}

func mountClient(mux router, d ClientDeps, hooks []httpx.OpHook) {
	clientusers.HandlerWithOptions(
		clientusers.NewStrictHandlerWithOptions(d.Users,
			[]clientusers.StrictMiddlewareFunc{strictHook[clientusers.StrictHandlerFunc](hooks)},
			clientusers.StrictHTTPServerOptions{RequestErrorHandlerFunc: requestError, ResponseErrorHandlerFunc: responseError}),
		clientusers.StdHTTPServerOptions{BaseRouter: mux, ErrorHandlerFunc: requestError})

	clientauth.HandlerWithOptions(
		clientauth.NewStrictHandlerWithOptions(d.Auth,
			[]clientauth.StrictMiddlewareFunc{strictHook[clientauth.StrictHandlerFunc](hooks)},
			clientauth.StrictHTTPServerOptions{RequestErrorHandlerFunc: requestError, ResponseErrorHandlerFunc: responseError}),
		clientauth.StdHTTPServerOptions{BaseRouter: mux, ErrorHandlerFunc: requestError})
}

func mountAdmin(mux router, d AdminDeps, hooks []httpx.OpHook) {
	adminusers.HandlerWithOptions(
		adminusers.NewStrictHandlerWithOptions(d.Users,
			[]adminusers.StrictMiddlewareFunc{strictHook[adminusers.StrictHandlerFunc](hooks)},
			adminusers.StrictHTTPServerOptions{RequestErrorHandlerFunc: requestError, ResponseErrorHandlerFunc: responseError}),
		adminusers.StdHTTPServerOptions{BaseRouter: mux, ErrorHandlerFunc: requestError})

	adminroles.HandlerWithOptions(
		adminroles.NewStrictHandlerWithOptions(d.Roles,
			[]adminroles.StrictMiddlewareFunc{strictHook[adminroles.StrictHandlerFunc](hooks)},
			adminroles.StrictHTTPServerOptions{RequestErrorHandlerFunc: requestError, ResponseErrorHandlerFunc: responseError}),
		adminroles.StdHTTPServerOptions{BaseRouter: mux, ErrorHandlerFunc: requestError})
}

// strictHook adapts the neutral hooks to the std strict middleware. Every
// generated package declares its own StrictHandlerFunc type with the same
// underlying func, hence the type parameter.
func strictHook[F ~func(context.Context, http.ResponseWriter, *http.Request, any) (any, error)](hooks []httpx.OpHook) func(F, string) F {
	return func(next F, op string) F {
		return func(ctx context.Context, w http.ResponseWriter, r *http.Request, req any) (any, error) {
			if err := runHooks(ctx, hooks, op, req); err != nil {
				return nil, err
			}
			return next(ctx, w, r, req)
		}
	}
}

func requestError(w http.ResponseWriter, r *http.Request, err error) {
	httpx.WriteError(w, r, httpx.DecodeError(err))
}

func responseError(w http.ResponseWriter, r *http.Request, err error) {
	httpx.WriteError(w, r, err)
}
