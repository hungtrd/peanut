package validator

import (
	"log/slog"
	"regexp"

	"github.com/go-playground/validator/v10"
)

// phonePattern accepts an optional single leading "+" followed by digits only.
// Length is validated separately via min/max tags.
var phonePattern = regexp.MustCompile(`^\+?[0-9]+$`)

func registerPhoneValidator(v *validator.Validate) {
	if err := v.RegisterValidation("phone", validatePhone); err != nil {
		slog.Error("failed to register phone validator", "error", err)
	}
}

// validatePhone reports whether s contains only digits with an optional leading "+".
// Empty is allowed (handled by the omitempty tag).
func validatePhone(fl validator.FieldLevel) bool {
	s := fl.Field().String()
	if s == "" {
		return true
	}
	return phonePattern.MatchString(s)
}
