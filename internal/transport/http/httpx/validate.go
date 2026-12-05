package httpx

import (
	"context"
	"reflect"

	"github.com/hungtrd/peanut/pkg/validator"
)

// Validate is an OpHook: it checks the validate tags on the request object's
// Body. The tags come from @oapiValidate in tsp/, and custom tags (rolecode,
// phone, ...) are registered in pkg/validator. None of the oapi-codegen strict
// servers does this, whatever the framework.
func Validate(_ context.Context, _ string, request any) error {
	v := reflect.ValueOf(request)
	if v.Kind() != reflect.Struct {
		return nil
	}
	body := v.FieldByName("Body")
	if !body.IsValid() || body.Kind() != reflect.Pointer || body.IsNil() {
		return nil
	}
	return validator.Validate(body.Interface())
}
