package dto_test

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/hungtrd/peanut/internal/dto"
	"github.com/hungtrd/peanut/openapi"
)

// A model pinned with @goType is no longer emitted by oapi-codegen, so a
// change in tsp/ no longer breaks the build. This does instead: every pinned
// schema must name a type listed here, and the type's JSON fields must match
// the schema's properties, required ones without omitempty.
func TestPinnedTypesMatchTheSpec(t *testing.T) {
	types := map[string]reflect.Type{
		"dto.ErrorResponse": reflect.TypeFor[dto.ErrorResponse](),
		"dto.ErrorDetail":   reflect.TypeFor[dto.ErrorDetail](),
		"dto.User":          reflect.TypeFor[dto.User](),
	}
	for _, spec := range []string{"client.yaml", "admin.yaml"} {
		for name, s := range loadSchemas(t, spec) {
			if s.GoType == "" || s.GoType == "string" {
				continue
			}
			t.Run(spec+"/"+name, func(t *testing.T) {
				rt, ok := types[s.GoType]
				if !ok {
					t.Fatalf("pinned to %s, which this test does not know", s.GoType)
				}
				fields := jsonFields(rt)
				for prop := range s.Properties {
					omit, ok := fields[prop]
					if !ok {
						t.Errorf("the spec has %q, %s does not", prop, s.GoType)
						continue
					}
					if required := slices.Contains(s.Required, prop); required == omit {
						t.Errorf("%q: required %v but omitempty %v", prop, required, omit)
					}
				}
				for f := range fields {
					if _, ok := s.Properties[f]; !ok {
						t.Errorf("%s has %q, the spec does not", s.GoType, f)
					}
				}
			})
		}
	}
}

type schema struct {
	GoType     string         `yaml:"x-go-type"`
	Required   []string       `yaml:"required"`
	Properties map[string]any `yaml:"properties"`
}

func loadSchemas(t *testing.T, name string) map[string]schema {
	t.Helper()
	raw, err := openapi.FS.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Components struct {
			Schemas map[string]schema `yaml:"schemas"`
		} `yaml:"components"`
	}
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Components.Schemas) == 0 {
		t.Fatalf("%s has no schema; the reader no longer matches the file", name)
	}
	return doc.Components.Schemas
}

// jsonFields maps each JSON name to whether it is omitempty.
func jsonFields(rt reflect.Type) map[string]bool {
	out := map[string]bool{}
	for i := range rt.NumField() {
		name, opts, _ := strings.Cut(rt.Field(i).Tag.Get("json"), ",")
		if name != "" && name != "-" {
			out[name] = strings.Contains(opts, "omitempty")
		}
	}
	return out
}
