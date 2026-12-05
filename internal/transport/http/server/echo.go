//go:build echo

package server

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v4"

	adminroles "github.com/hungtrd/peanut/gen/api/admin/roles"
	adminusers "github.com/hungtrd/peanut/gen/api/admin/users"
	clientauth "github.com/hungtrd/peanut/gen/api/client/auth"
	clientusers "github.com/hungtrd/peanut/gen/api/client/users"
	"github.com/hungtrd/peanut/internal/transport/http/httpx"
	"github.com/hungtrd/peanut/pkg/apperr"
)

// Framework names the adapter compiled in.
const Framework = "echo"

type router = *echo.Echo

func newRouter(mount func(router)) http.Handler {
	e := echo.New()
	e.HideBanner = true
	e.HidePort = true
	// Every error, from routing, binding or a handler, ends here.
	e.HTTPErrorHandler = func(err error, c echo.Context) {
		if c.Response().Committed {
			return
		}
		httpx.WriteError(c.Response(), c.Request(), fromEcho(err))
	}
	mount(e)
	return e
}

func mountClient(e router, d ClientDeps, hooks []httpx.OpHook) {
	clientusers.RegisterHandlers(e, clientusers.NewStrictHandler(d.Users,
		[]clientusers.StrictMiddlewareFunc{strictHook[clientusers.StrictHandlerFunc](hooks)}))
	clientauth.RegisterHandlers(e, clientauth.NewStrictHandler(d.Auth,
		[]clientauth.StrictMiddlewareFunc{strictHook[clientauth.StrictHandlerFunc](hooks)}))
}

func mountAdmin(e router, d AdminDeps, hooks []httpx.OpHook) {
	adminusers.RegisterHandlers(e, adminusers.NewStrictHandler(d.Users,
		[]adminusers.StrictMiddlewareFunc{strictHook[adminusers.StrictHandlerFunc](hooks)}))
	adminroles.RegisterHandlers(e, adminroles.NewStrictHandler(d.Roles,
		[]adminroles.StrictMiddlewareFunc{strictHook[adminroles.StrictHandlerFunc](hooks)}))
}

func strictHook[F ~func(echo.Context, any) (any, error)](hooks []httpx.OpHook) func(F, string) F {
	return func(next F, op string) F {
		return func(c echo.Context, req any) (any, error) {
			if err := runHooks(c.Request().Context(), hooks, op, req); err != nil {
				return nil, err
			}
			return next(c, req)
		}
	}
}

// fromEcho maps echo's own errors onto the app's codes. Handler errors are
// already *apperr.Error and pass through.
func fromEcho(err error) error {
	if apperr.As(err) != nil {
		return err
	}
	var he *echo.HTTPError
	if !errors.As(err, &he) {
		return err
	}
	switch {
	case he.Code == http.StatusNotFound, he.Code == http.StatusMethodNotAllowed:
		return apperr.NotFound("route")
	case he.Code == http.StatusRequestEntityTooLarge:
		return apperr.Wrap(apperr.CodePayloadTooLarge, "request body too large", err)
	case he.Code == http.StatusUnsupportedMediaType:
		return apperr.Wrap(apperr.CodeUnsupportedType, "unsupported content type", err)
	case he.Code < http.StatusInternalServerError:
		return httpx.DecodeError(err)
	default:
		return err
	}
}
