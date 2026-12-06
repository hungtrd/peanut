// Package middleware is plain net/http middleware. The adapters wrap the
// framework's whole handler in it, so it runs the same under std, echo and gin.
package middleware

import (
	"context"
	"log/slog"
	"mime"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/hungtrd/peanut/internal/appctx"
	"github.com/hungtrd/peanut/internal/transport/http/httpx"
	"github.com/hungtrd/peanut/pkg/apperr"
)

// Middleware is the only middleware shape in the app.
type Middleware func(http.Handler) http.Handler

// Chain applies mws so that the first one is the outermost.
func Chain(h http.Handler, mws ...Middleware) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}

// Recovery turns a panic into a 500. It must be the outermost middleware.
func Recovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				if rec == http.ErrAbortHandler {
					panic(rec)
				}
				slog.ErrorContext(r.Context(), "panic recovered", "panic", rec)
				httpx.WriteError(w, r, apperr.New(apperr.CodeInternal, "internal server error"))
			}
		}()
		next.ServeHTTP(w, r)
	})
}

const maxRequestIDLen = 128

// RequestContext puts the request id (the caller's X-Request-ID when it is
// sane, a new one otherwise), the client IP and an empty RequestInfo into the
// context, and echoes the id back.
func RequestContext(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-ID")
		if id == "" || len(id) > maxRequestIDLen || !printable(id) {
			id = uuid.NewString()
		}
		w.Header().Set("X-Request-ID", id)

		ctx := appctx.WithRequestID(r.Context(), id)
		ctx = appctx.WithClientIP(ctx, remoteIP(r))
		ctx = appctx.WithRequestInfo(ctx, &appctx.RequestInfo{})
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// BodyLimit refuses a declared body above max with 413 and caps the rest.
func BodyLimit(max int64) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.ContentLength > max {
				httpx.WriteError(w, r, apperr.New(apperr.CodePayloadTooLarge, "request body too large"))
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, max)
			next.ServeHTTP(w, r)
		})
	}
}

var bodyTypes = map[string]bool{
	"application/json":                  true,
	"application/x-www-form-urlencoded": true,
	"multipart/form-data":               true,
}

// RequireContentType refuses a body without a known media type. echo would
// refuse it on its own and std and gin would not; deciding it here keeps the
// three the same.
func RequireContentType(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength != 0 && r.Body != nil && r.Body != http.NoBody {
			mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
			if err != nil || !bodyTypes[mt] {
				httpx.WriteError(w, r, apperr.New(apperr.CodeUnsupportedType, "unsupported content type"))
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// PrincipalResolver turns a credential (a session cookie value, a bearer
// token) into a principal.
type PrincipalResolver interface {
	Resolve(ctx context.Context, credential string) (appctx.Principal, bool)
}

// Authenticate attaches the principal of a valid session cookie. Neither
// Authenticate nor AuthenticateBearer refuses a request: whether an operation
// needs a principal is the route policy's call.
func Authenticate(cookieName string, sessions PrincipalResolver) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if c, err := r.Cookie(cookieName); err == nil {
				r = withPrincipal(r, sessions, c.Value)
			}
			next.ServeHTTP(w, r)
		})
	}
}

// AuthenticateBearer attaches the principal of a valid
// "Authorization: Bearer <token>" header.
func AuthenticateBearer(tokens PrincipalResolver) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			scheme, token, ok := strings.Cut(r.Header.Get("Authorization"), " ")
			if ok && strings.EqualFold(scheme, "Bearer") && token != "" {
				r = withPrincipal(r, tokens, token)
			}
			next.ServeHTTP(w, r)
		})
	}
}

func withPrincipal(r *http.Request, resolver PrincipalResolver, credential string) *http.Request {
	if p, ok := resolver.Resolve(r.Context(), credential); ok {
		return r.WithContext(appctx.WithPrincipal(r.Context(), p))
	}
	return r
}

// Logging writes one access line per request with the operation id the
// adapter recorded, which no router-specific pattern can give here.
func Logging(logger *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
			next.ServeHTTP(rec, r)

			op := ""
			if info := appctx.Info(r.Context()); info != nil {
				op = info.OperationID
			}
			logger.InfoContext(r.Context(), "access",
				"http.request.method", r.Method,
				"url.path", r.URL.Path,
				"operation_id", op,
				"http.response.status_code", rec.status,
				"duration_ms", time.Since(start).Milliseconds(),
				"request_id", appctx.RequestID(r.Context()),
			)
		})
	}
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

func (s *statusRecorder) Unwrap() http.ResponseWriter { return s.ResponseWriter }

func remoteIP(r *http.Request) string {
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		return host
	}
	return r.RemoteAddr
}

func printable(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < 0x21 || s[i] > 0x7e {
			return false
		}
	}
	return true
}
