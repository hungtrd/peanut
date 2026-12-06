package validator

import (
	"time"

	"github.com/go-playground/validator/v10"
)

func registerDateValidator(v *validator.Validate) {
	_ = v.RegisterValidation("date", func(fl validator.FieldLevel) bool {
		s := fl.Field().String()
		if s == "" {
			return true
		}
		_, err := time.Parse("2006-01-02", s)
		return err == nil
	})
}
