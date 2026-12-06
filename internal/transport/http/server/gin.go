//go:build gin

package server

import (
	"net/http"

	"github.com/gin-gonic/gin"

	adminroles "github.com/hungtrd/peanut/gen/api/admin/roles"
	adminusers "github.com/hungtrd/peanut/gen/api/admin/users"
	clientauth "github.com/hungtrd/peanut/gen/api/client/auth"
	clientusers "github.com/hungtrd/peanut/gen/api/client/users"
	"github.com/hungtrd/peanut/internal/transport/http/httpx"
)

// Framework names the adapter compiled in.
const Framework = "gin"

type router = *gin.Engine

func newRouter(mount func(router)) http.Handler {
	gin.SetMode(gin.ReleaseMode)
	g := gin.New()
	// The gin strict server hands *gin.Context to the handler as its
	// context.Context. Without fallback, ctx.Value ignores the request context,
	// so appctx (request id, principal) would read empty in every handler.
	g.ContextWithFallback = true
	g.NoRoute(func(c *gin.Context) { notFound(c.Writer, c.Request) })
	mount(g)
	return g
}

func mountClient(g router, d ClientDeps, hooks []httpx.OpHook) {
	clientusers.RegisterHandlersWithOptions(g,
		clientusers.NewStrictHandlerWithOptions(d.Users,
			[]clientusers.StrictMiddlewareFunc{strictHook[clientusers.StrictHandlerFunc](hooks)},
			clientusers.StrictGinServerOptions{
				RequestErrorHandlerFunc: requestError, HandlerErrorFunc: responseError, ResponseErrorHandlerFunc: responseError,
			}),
		clientusers.GinServerOptions{ErrorHandler: paramError})

	clientauth.RegisterHandlersWithOptions(g,
		clientauth.NewStrictHandlerWithOptions(d.Auth,
			[]clientauth.StrictMiddlewareFunc{strictHook[clientauth.StrictHandlerFunc](hooks)},
			clientauth.StrictGinServerOptions{
				RequestErrorHandlerFunc: requestError, HandlerErrorFunc: responseError, ResponseErrorHandlerFunc: responseError,
			}),
		clientauth.GinServerOptions{ErrorHandler: paramError})
}

func mountAdmin(g router, d AdminDeps, hooks []httpx.OpHook) {
	adminusers.RegisterHandlersWithOptions(g,
		adminusers.NewStrictHandlerWithOptions(d.Users,
			[]adminusers.StrictMiddlewareFunc{strictHook[adminusers.StrictHandlerFunc](hooks)},
			adminusers.StrictGinServerOptions{
				RequestErrorHandlerFunc: requestError, HandlerErrorFunc: responseError, ResponseErrorHandlerFunc: responseError,
			}),
		adminusers.GinServerOptions{ErrorHandler: paramError})

	adminroles.RegisterHandlersWithOptions(g,
		adminroles.NewStrictHandlerWithOptions(d.Roles,
			[]adminroles.StrictMiddlewareFunc{strictHook[adminroles.StrictHandlerFunc](hooks)},
			adminroles.StrictGinServerOptions{
				RequestErrorHandlerFunc: requestError, HandlerErrorFunc: responseError, ResponseErrorHandlerFunc: responseError,
			}),
		adminroles.GinServerOptions{ErrorHandler: paramError})
}

func strictHook[F ~func(*gin.Context, any) (any, error)](hooks []httpx.OpHook) func(F, string) F {
	return func(next F, op string) F {
		return func(c *gin.Context, req any) (any, error) {
			if err := runHooks(c.Request.Context(), hooks, op, req); err != nil {
				return nil, err
			}
			// The handler receives this *gin.Context as its context.Context and
			// passes it down to the store. gin reuses the original for the next
			// request, while database/sql keeps watching a query's ctx after the
			// call returns: that is a data race and a cancellation leaking across
			// requests. A copy is never reused. The response is still written
			// through the original by the generated code.
			return next(c.Copy(), req)
		}
	}
}

func requestError(c *gin.Context, err error) {
	httpx.WriteError(c.Writer, c.Request, httpx.DecodeError(err))
}

func responseError(c *gin.Context, err error) {
	httpx.WriteError(c.Writer, c.Request, err)
}

func paramError(c *gin.Context, err error, _ int) {
	httpx.WriteError(c.Writer, c.Request, httpx.DecodeError(err))
}
