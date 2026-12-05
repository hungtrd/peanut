package bootstrap_test

import (
	"slices"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/hungtrd/peanut/openapi"
	"github.com/hungtrd/peanut/pkg/apperr"
)

// Every code the Go side can send is declared with apperr.Define, and the
// client learns the list from the ErrorCode union in tsp/models/error.tsp.
// bootstrap links every domain, so apperr.Codes() here is the whole registry.
// A code added on one side only fails this test.
func TestErrorCodesMatchTheSpec(t *testing.T) {
	want := apperr.Codes()
	for _, spec := range []string{"client.yaml", "admin.yaml"} {
		t.Run(spec, func(t *testing.T) {
			got := specErrorCodes(t, spec)
			for _, c := range want {
				if !slices.Contains(got, c) {
					t.Errorf("%s is declared in Go but missing from union ErrorCode (tsp/models/error.tsp)", c)
				}
			}
			for _, c := range got {
				if !slices.Contains(want, c) {
					t.Errorf("%s is in union ErrorCode but no Go package declares it with apperr.Define", c)
				}
			}
		})
	}
}

func specErrorCodes(t *testing.T, name string) []string {
	t.Helper()
	raw, err := openapi.FS.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Components struct {
			Schemas map[string]struct {
				AnyOf []struct {
					Enum []string `yaml:"enum"`
				} `yaml:"anyOf"`
			} `yaml:"schemas"`
		} `yaml:"components"`
	}
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	s, ok := doc.Components.Schemas["Peanut.ErrorCode"]
	if !ok {
		t.Fatalf("%s has no schema Peanut.ErrorCode", name)
	}
	var codes []string
	for _, v := range s.AnyOf {
		codes = append(codes, v.Enum...)
	}
	if len(codes) == 0 {
		t.Fatalf("%s: Peanut.ErrorCode lists no code; the reader no longer matches the file", name)
	}
	return codes
}
