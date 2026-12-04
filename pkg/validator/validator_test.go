package validator_test

import (
	"fmt"
	"maps"
	"strings"
	"testing"

	"github.com/hungtrd/peanut/pkg/apperr"
	"github.com/hungtrd/peanut/pkg/validator"
)

func TestCustomTags(t *testing.T) {
	type roleCode struct {
		V string `json:"v" validate:"rolecode"`
	}
	type password struct {
		V string `json:"v" validate:"password"`
	}
	type phone struct {
		V string `json:"v" validate:"omitempty,phone"`
	}
	type date struct {
		V string `json:"v" validate:"omitempty,date"`
	}

	cases := []struct {
		name string
		in   any
		ok   bool
	}{
		{"rolecode: simple", roleCode{"admin"}, true},
		{"rolecode: underscore and digits", roleCode{"ops_2"}, true},
		{"rolecode: 32 chars", roleCode{"a" + strings.Repeat("b", 31)}, true},
		{"rolecode: 33 chars", roleCode{"a" + strings.Repeat("b", 32)}, false},
		{"rolecode: one char", roleCode{"a"}, false},
		{"rolecode: upper case", roleCode{"Admin"}, false},
		{"rolecode: leading digit", roleCode{"1admin"}, false},
		{"rolecode: separator", roleCode{"role:admin"}, false},
		{"rolecode: empty", roleCode{""}, false},
		{"password: all classes", password{"Abcdef1!"}, true},
		{"password: no symbol", password{"Abcdef12"}, false},
		{"phone: plus and digits", phone{"+84901234567"}, true},
		{"phone: dash", phone{"090-123"}, false},
		{"phone: empty with omitempty", phone{""}, true},
		{"date: iso", date{"2026-11-18"}, true},
		{"date: wrong day", date{"2026-02-30"}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := validator.Validate(tc.in)
			if tc.ok && err != nil {
				t.Fatalf("want valid, got %v", err)
			}
			if !tc.ok && !apperr.Is(err, apperr.CodeValidation) {
				t.Fatalf("want VALIDATION_ERROR, got %v", err)
			}
		})
	}
}

func TestDetailsUseJSONNamesAndTags(t *testing.T) {
	type SetRoles struct {
		Roles []string `json:"roles" validate:"required,unique,dive,rolecode"`
	}
	err := validator.Validate(SetRoles{Roles: []string{"admin", "Bad Role"}})
	e := apperr.As(err)
	if e == nil {
		t.Fatalf("want *apperr.Error, got %v", err)
	}
	if len(e.Details) != 1 {
		t.Fatalf("details: %#v", e.Details)
	}
	d := e.Details[0]
	if d.Field != "roles[1]" || d.Code != "rolecode" || d.Params["min"] != "2" || d.Params["max"] != "32" {
		t.Fatalf("detail: %+v", d)
	}
	if strings.Contains(e.Message, "SetRoles") || strings.Contains(e.Message, "Key:") {
		t.Fatalf("message leaks the Go struct: %q", e.Message)
	}
}

func TestDetailParams(t *testing.T) {
	type Address struct {
		City string `json:"city" validate:"required"`
	}
	type Form struct {
		Password string  `json:"password" validate:"min=8"`
		Kind     string  `json:"kind" validate:"oneof=a b"`
		Code     string  `json:"code" validate:"len=4"`
		Start    string  `json:"start" validate:"required"`
		End      string  `json:"end" validate:"eqfield=Start"`
		Address  Address `json:"address"`
	}
	err := validator.Validate(Form{Password: "hunter2", Kind: "c", Code: "123", End: "x"})
	e := apperr.As(err)
	if e == nil {
		t.Fatalf("want *apperr.Error, got %v", err)
	}
	got := map[string]apperr.Detail{}
	for _, d := range e.Details {
		got[d.Field] = d
	}
	want := map[string]struct {
		code   string
		params map[string]string
	}{
		"password":     {"min", map[string]string{"min": "8"}},
		"kind":         {"oneof", map[string]string{"values": "a b"}},
		"code":         {"len", map[string]string{"len": "4"}},
		"start":        {"required", nil},
		"end":          {"eqfield", map[string]string{"param": "Start"}},
		"address.city": {"required", nil},
	}
	if len(got) != len(want) {
		t.Fatalf("details: %+v", e.Details)
	}
	for field, w := range want {
		d, ok := got[field]
		if !ok || d.Code != w.code || !maps.Equal(d.Params, w.params) {
			t.Errorf("%s: got %+v, want code %s params %v", field, d, w.code, w.params)
		}
	}
	// The value the user typed never comes back: it may be a password.
	if strings.Contains(err.Error(), "hunter2") || strings.Contains(fmt.Sprint(e.Details), "hunter2") {
		t.Fatalf("value echoed: %v", err)
	}
}
