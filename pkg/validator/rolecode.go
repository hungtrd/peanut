package validator

import (
	"log/slog"
	"regexp"

	"github.com/go-playground/validator/v10"
)

// roleCodePattern is the shape of roles.code: a lower-case letter, then
// lower-case letters, digits or underscores, 2 to 32 characters in all. The
// code ends up as an authorization subject, so it must stay free of spaces
// and separators.
var roleCodePattern = regexp.MustCompile(`^[a-z][a-z0-9_]{1,31}$`)

func registerRoleCodeValidator(v *validator.Validate) {
	if err := v.RegisterValidation("rolecode", validateRoleCode); err != nil {
		slog.Error("failed to register rolecode validator", "error", err)
	}
}

// validateRoleCode reports whether the field is a well-formed role code.
// Empty is refused: a role code is never optional once present (use
// omitempty on the field to allow it to be absent).
func validateRoleCode(fl validator.FieldLevel) bool {
	return roleCodePattern.MatchString(fl.Field().String())
}
