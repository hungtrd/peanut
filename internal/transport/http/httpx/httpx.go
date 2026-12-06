// Package httpx is the framework-neutral HTTP toolkit: the one place an error
// becomes a JSON body, the request validation, and the operation hook type the
// framework adapters run before every handler.
package httpx

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/hungtrd/peanut/internal/appctx"
	"github.com/hungtrd/peanut/internal/dto"
	"github.com/hungtrd/peanut/pkg/apperr"
)

// OpHook runs before an operation's handler, after the request was decoded.
// It sees the operation id from the spec and the typed request object, and
// knows nothing of the framework. A non-nil error stops the request.
type OpHook func(ctx context.Context, operationID string, request any) error

// WriteJSON writes v with status. HTML escaping is off so URLs survive.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

// statusOf maps a kind to its status. The kind, not the code, decides it,
// so a domain code needs no entry here.
var statusOf = map[apperr.Kind]int{
	apperr.KindBadRequest:           http.StatusBadRequest,
	apperr.KindUnauthorized:         http.StatusUnauthorized,
	apperr.KindForbidden:            http.StatusForbidden,
	apperr.KindNotFound:             http.StatusNotFound,
	apperr.KindConflict:             http.StatusConflict,
	apperr.KindPayloadTooLarge:      http.StatusRequestEntityTooLarge,
	apperr.KindUnsupportedMediaType: http.StatusUnsupportedMediaType,
	apperr.KindInternal:             http.StatusInternalServerError,
}

// Status is the HTTP status of err: 500 unless it is an *apperr.Error of a
// known kind.
func Status(err error) int {
	if e := apperr.As(err); e != nil {
		if s, ok := statusOf[e.Kind()]; ok {
			return s
		}
	}
	return http.StatusInternalServerError
}

// WriteError is the only place an error turns into a response. An error that
// is not an *apperr.Error, and any 500, goes out as a bare INTERNAL_ERROR: its
// message may carry a DSN or a path and must not reach the client.
func WriteError(w http.ResponseWriter, r *http.Request, err error) {
	ctx := r.Context()
	reqID := appctx.RequestID(ctx)
	e := apperr.As(err)
	status := Status(err)
	if e == nil || status >= http.StatusInternalServerError {
		slog.ErrorContext(ctx, "internal error", "err", err, "request_id", reqID)
		WriteJSON(w, http.StatusInternalServerError, dto.ErrorResponse{
			Code: apperr.CodeInternal.Code(), Message: "internal server error", RequestID: reqID,
		})
		return
	}
	body := dto.ErrorResponse{Code: e.Code(), Message: e.Message, Params: e.Params, RequestID: reqID}
	for _, d := range e.Details {
		body.Details = append(body.Details, dto.ErrorDetail{Field: d.Field, Code: d.Code, Params: d.Params})
	}
	WriteJSON(w, status, body)
}

// DecodeError classifies a failure to read the request (path, query, body)
// reported by a generated wrapper. Every framework reports these differently,
// so they all collapse into one code; the cause stays in the log only.
func DecodeError(err error) error {
	if apperr.As(err) != nil {
		return err
	}
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		return apperr.Wrap(apperr.CodePayloadTooLarge, "request body too large", err)
	}
	return apperr.Wrap(apperr.CodeBadRequest, "malformed request", err)
}
