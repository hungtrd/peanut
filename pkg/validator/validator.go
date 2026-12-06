package validator

import (
	"errors"
	"maps"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"

	"github.com/hungtrd/peanut/pkg/apperr"
)

var v *validator.Validate

func init() {
	v = validator.New(validator.WithRequiredStructEnabled())

	// Use the json name in field paths ("display_name", not "DisplayName").
	v.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		return name
	})

	registerPasswordValidator(v)
	registerDateValidator(v)
	registerPhoneValidator(v)
	registerRoleCodeValidator(v)
}

// Validate validates a struct using its `validate` tags. A failure is a
// VALIDATION_ERROR with one apperr.Detail per field: code is the failing
// tag, params name the tag's parameter. The value itself is never copied
// into the error: it may be a password.
func Validate(s any) error {
	err := v.Struct(s)
	if err == nil {
		return nil
	}
	var ve validator.ValidationErrors
	if !errors.As(err, &ve) {
		return apperr.Wrap(apperr.CodeValidation, "invalid request", err)
	}
	details := make([]apperr.Detail, 0, len(ve))
	msgs := make([]string, 0, len(ve))
	for _, fe := range ve {
		details = append(details, apperr.Detail{
			Field:  fieldPath(fe),
			Code:   fe.Tag(),
			Params: tagParams(fe),
		})
		msgs = append(msgs, fieldErrorMessage(fe))
	}
	return apperr.New(apperr.CodeValidation, strings.Join(msgs, "; ")).WithDetails(details...)
}

// RegisterValidation registers a custom validation function for the given tag name.
// Call this during init() or application startup before serving requests.
func RegisterValidation(tag string, fn validator.Func) error {
	return v.RegisterValidation(tag, fn)
}

// fieldPath is the JSON path of the field without the root struct's name:
// "roles[1]", "address.city".
func fieldPath(fe validator.FieldError) string {
	ns := fe.Namespace()
	if _, rest, ok := strings.Cut(ns, "."); ok {
		return rest
	}
	return fe.Field()
}

// paramName gives a tag's parameter a name the client can interpolate
// ({min}, {values}); a tag not listed here sends it as {param}.
var paramName = map[string]string{
	"min": "min", "max": "max", "len": "len",
	"gt": "gt", "gte": "gte", "lt": "lt", "lte": "lte",
	"eq": "eq", "ne": "ne",
	"oneof": "values",
}

// fixedParams are the limits a custom tag enforces without a parameter, so
// the client can say "2 to 32 characters" without hard-coding it.
var fixedParams = map[string]map[string]string{
	"rolecode": {"min": "2", "max": "32"},
}

func tagParams(fe validator.FieldError) map[string]string {
	if p, ok := fixedParams[fe.Tag()]; ok {
		return maps.Clone(p)
	}
	if fe.Param() == "" {
		return nil
	}
	name, ok := paramName[fe.Tag()]
	if !ok {
		name = "param"
	}
	return map[string]string{name: fe.Param()}
}

// fieldErrorMessage is the English fallback that goes into the top-level
// message. The client builds its own text from the details.
func fieldErrorMessage(fe validator.FieldError) string {
	field := fieldPath(fe)
	switch fe.Tag() {
	case "required":
		return field + " is required"
	case "min":
		return field + " must be at least " + fe.Param() + " long"
	case "max":
		return field + " must be at most " + fe.Param() + " long"
	case "email":
		return field + " must be a valid email"
	case "password":
		return field + " must contain uppercase, lowercase, digit, and special character"
	case "date":
		return field + " must be a valid date (YYYY-MM-DD)"
	case "phone":
		return field + " must contain only digits and an optional leading +"
	case "rolecode":
		return field + " must start with a lower-case letter and contain only a-z, 0-9 and _ (2 to 32 characters)"
	case "unique":
		return field + " must not contain duplicates"
	default:
		return field + " failed " + fe.Tag() + " validation"
	}
}
