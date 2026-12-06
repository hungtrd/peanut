package validator

import (
	"log/slog"
	"unicode"

	"github.com/go-playground/validator/v10"
)

func registerPasswordValidator(v *validator.Validate) {
	err := v.RegisterValidation("password", validatePassword)
	if err != nil {
		slog.Error("failed to register password validator", "error", err)
	}
}

// validatePassword checks that the string contains at least one uppercase letter,
// one lowercase letter, one digit, and one special (punct/symbol) character.
func validatePassword(fl validator.FieldLevel) bool {
	s := fl.Field().String()
	var hasUpper, hasLower, hasDigit, hasSpecial bool
	for _, r := range s {
		switch {
		case unicode.IsUpper(r):
			hasUpper = true
		case unicode.IsLower(r):
			hasLower = true
		case unicode.IsDigit(r):
			hasDigit = true
		case unicode.IsPunct(r) || unicode.IsSymbol(r):
			hasSpecial = true
		}
	}
	return hasUpper && hasLower && hasDigit && hasSpecial
}
