// Package appctx carries per-request values from the HTTP middleware to the
// handlers and the domain. It is the only way a framework-neutral handler
// learns about the request beyond its typed request object.
package appctx

import (
	"context"

	"github.com/google/uuid"
)

type ctxKey int

const (
	keyRequestID ctxKey = iota
	keyClientIP
	keyPrincipal
	keyRequestInfo
)

// Principal is the authenticated caller.
type Principal struct {
	UserID   uuid.UUID
	Username string
}

// RequestInfo is filled in while the request runs, by code that sits inside
// the framework, and read after it by middleware that sits outside it. The
// access log learns the operation id this way, whatever the router.
type RequestInfo struct {
	OperationID string
}

func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, keyRequestID, id)
}

func RequestID(ctx context.Context) string {
	s, _ := ctx.Value(keyRequestID).(string)
	return s
}

func WithClientIP(ctx context.Context, ip string) context.Context {
	return context.WithValue(ctx, keyClientIP, ip)
}

func ClientIP(ctx context.Context) string {
	s, _ := ctx.Value(keyClientIP).(string)
	return s
}

func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, keyPrincipal, p)
}

// PrincipalFrom returns the caller and whether one is authenticated.
func PrincipalFrom(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(keyPrincipal).(Principal)
	return p, ok
}

func WithRequestInfo(ctx context.Context, info *RequestInfo) context.Context {
	return context.WithValue(ctx, keyRequestInfo, info)
}

// Info returns the request's mutable info, or nil outside an HTTP request.
func Info(ctx context.Context) *RequestInfo {
	i, _ := ctx.Value(keyRequestInfo).(*RequestInfo)
	return i
}
