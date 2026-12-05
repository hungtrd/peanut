// Package dto holds the wire types shared by every generated API package and
// every module. A model in tsp/ pins its Go type here with @goType, so
// oapi-codegen emits no struct of its own; schema_test.go checks that the
// fields still match the spec.
//
// dto knows no domain type: the mapping lives in handler/view.
package dto

import (
	"time"

	"github.com/google/uuid"
)

// ErrorResponse is the body of every error answer, whatever the status.
// The client translates Code (errors.<code>) with Params; Message is an
// English fallback for logs and developers.
type ErrorResponse struct {
	Code      string            `json:"code"`
	Message   string            `json:"message"`
	Params    map[string]string `json:"params,omitempty"`
	Details   []ErrorDetail     `json:"details,omitempty"`
	RequestID string            `json:"request_id,omitempty"`
}

// ErrorDetail is one field's failure: code is the validator tag (required,
// min, rolecode...) or a business check (exists).
type ErrorDetail struct {
	Field  string            `json:"field"`
	Code   string            `json:"code"`
	Params map[string]string `json:"params,omitempty"`
}

// User is the user as both modules show it.
type User struct {
	ID          uuid.UUID `json:"id"`
	Email       string    `json:"email"`
	DisplayName string    `json:"display_name"`
	Roles       []string  `json:"roles"`
	CreatedAt   time.Time `json:"created_at"`
}
