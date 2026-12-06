// Package apperr is the error type every layer returns when the caller must
// see a specific code. Anything else becomes a bare 500 at the HTTP edge.
//
// A code is declared once with Define, next to the code that returns it:
// general codes here, domain codes in their domain package. The client keys
// its translations on the code (errors.<CODE>), so a code never changes once
// published. The kind decides the HTTP status (see httpx.WriteError); this
// package knows nothing of HTTP.
package apperr

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"sync"
)

// Kind is the class of failure. Several codes share a kind, and the kind is
// all the transport needs to pick a status.
type Kind int

const (
	KindInternal Kind = iota
	KindBadRequest
	KindUnauthorized
	KindForbidden
	KindNotFound
	KindConflict
	KindPayloadTooLarge
	KindUnsupportedMediaType
)

var kindNames = [...]string{
	KindInternal:             "internal",
	KindBadRequest:           "bad_request",
	KindUnauthorized:         "unauthorized",
	KindForbidden:            "forbidden",
	KindNotFound:             "not_found",
	KindConflict:             "conflict",
	KindPayloadTooLarge:      "payload_too_large",
	KindUnsupportedMediaType: "unsupported_media_type",
}

func (k Kind) String() string {
	if k >= 0 && int(k) < len(kindNames) {
		return kindNames[k]
	}
	return fmt.Sprintf("kind(%d)", int(k))
}

// Def is a declared code. It is not an error itself; New and Wrap make one.
type Def struct {
	code string
	kind Kind
}

func (d *Def) Code() string { return d.code }
func (d *Def) Kind() Kind   { return d.kind }

var (
	codePattern = regexp.MustCompile(`^[A-Z][A-Z0-9]*(_[A-Z0-9]+)*$`)
	registryMu  sync.Mutex
	registry    = map[string]*Def{}
)

// Define declares a code. Call it from a package-level var: a malformed or
// duplicate code panics at startup, not on the first request that hits it.
func Define(code string, kind Kind) *Def {
	if !codePattern.MatchString(code) {
		panic(fmt.Sprintf("apperr.Define: %q is not UPPER_SNAKE", code))
	}
	registryMu.Lock()
	defer registryMu.Unlock()
	if _, dup := registry[code]; dup {
		panic(fmt.Sprintf("apperr.Define: %q is declared twice", code))
	}
	d := &Def{code: code, kind: kind}
	registry[code] = d
	return d
}

// Codes lists every declared code, sorted. Only the packages linked into the
// binary have declared theirs.
func Codes() []string {
	registryMu.Lock()
	defer registryMu.Unlock()
	out := make([]string, 0, len(registry))
	for c := range registry {
		out = append(out, c)
	}
	slices.Sort(out)
	return out
}

// General codes. A domain declares its own, more specific ones.
var (
	CodeBadRequest      = Define("BAD_REQUEST", KindBadRequest)
	CodeValidation      = Define("VALIDATION_ERROR", KindBadRequest)
	CodeUnauthorized    = Define("UNAUTHORIZED", KindUnauthorized)
	CodeForbidden       = Define("FORBIDDEN", KindForbidden)
	CodeNotFound        = Define("NOT_FOUND", KindNotFound)
	CodeConflict        = Define("CONFLICT", KindConflict)
	CodePayloadTooLarge = Define("PAYLOAD_TOO_LARGE", KindPayloadTooLarge)
	CodeUnsupportedType = Define("UNSUPPORTED_MEDIA_TYPE", KindUnsupportedMediaType)
	CodeInternal        = Define("INTERNAL_ERROR", KindInternal)
)

// Detail is one field's failure. Code is the validator tag (required, min,
// rolecode...) or a business check (exists). Params are the values the
// client interpolates; never the value the user typed, which may be a
// password.
type Detail struct {
	Field  string
	Code   string
	Params map[string]string
}

// Error carries a code for the client, an English message for logs and
// developers, interpolation params, per-field details, and a cause that only
// goes to the log.
type Error struct {
	Def     *Def
	Message string
	Params  map[string]string
	Details []Detail
	Cause   error
}

func (e *Error) Code() string { return e.Def.code }
func (e *Error) Kind() Kind   { return e.Def.kind }

func (e *Error) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("[%s] %s: %v", e.Def.code, e.Message, e.Cause)
	}
	return fmt.Sprintf("[%s] %s", e.Def.code, e.Message)
}

func (e *Error) Unwrap() error { return e.Cause }

func (d *Def) New(msg string) *Error { return &Error{Def: d, Message: msg} }

func (d *Def) Wrap(msg string, cause error) *Error {
	return &Error{Def: d, Message: msg, Cause: cause}
}

func New(d *Def, msg string) *Error               { return d.New(msg) }
func Wrap(d *Def, msg string, cause error) *Error { return d.Wrap(msg, cause) }

// WithParams sets the values the client interpolates into its message.
func (e *Error) WithParams(p map[string]string) *Error {
	e.Params = p
	return e
}

func (e *Error) WithDetails(d ...Detail) *Error {
	e.Details = d
	return e
}

func BadRequest(msg string) *Error   { return CodeBadRequest.New(msg) }
func Unauthorized(msg string) *Error { return CodeUnauthorized.New(msg) }
func Forbidden(msg string) *Error    { return CodeForbidden.New(msg) }
func NotFound(what string) *Error    { return CodeNotFound.New(what + " not found") }
func Conflict(msg string) *Error     { return CodeConflict.New(msg) }

// As returns the *Error inside err, or nil.
func As(err error) *Error {
	var e *Error
	if errors.As(err, &e) {
		return e
	}
	return nil
}

// Is reports whether err carries the code d.
func Is(err error, d *Def) bool {
	e := As(err)
	return e != nil && e.Def == d
}

// IsKind reports whether err carries a code of kind k.
func IsKind(err error, k Kind) bool {
	e := As(err)
	return e != nil && e.Def.kind == k
}
