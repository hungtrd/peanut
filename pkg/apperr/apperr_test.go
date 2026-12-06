package apperr_test

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/hungtrd/peanut/pkg/apperr"
)

var errTestThing = apperr.Define("TEST_THING_GONE", apperr.KindNotFound)

func TestDefineRefusesBadAndDuplicateCodes(t *testing.T) {
	for _, code := range []string{"lower", "Mixed_Case", "TRAILING_", "_LEADING", "DOUBLE__UNDERSCORE", "", "NOT_FOUND", "TEST_THING_GONE"} {
		t.Run(code, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatalf("Define(%q) did not panic", code)
				}
			}()
			apperr.Define(code, apperr.KindBadRequest)
		})
	}
}

func TestIsMatchesTheDefThroughWrapping(t *testing.T) {
	err := fmt.Errorf("context: %w", errTestThing.New("thing not found"))
	if !apperr.Is(err, errTestThing) || apperr.Is(err, apperr.CodeNotFound) {
		t.Fatal("Is must match the exact code, not another code of the same kind")
	}
	if !apperr.IsKind(err, apperr.KindNotFound) {
		t.Fatal("IsKind must see the kind")
	}
	if apperr.Is(errors.New("plain"), errTestThing) {
		t.Fatal("a plain error carries no code")
	}
}

func TestCodesListsEveryDefinedCode(t *testing.T) {
	codes := apperr.Codes()
	if !slices.IsSorted(codes) || !slices.Contains(codes, "INTERNAL_ERROR") || !slices.Contains(codes, "TEST_THING_GONE") {
		t.Fatalf("codes: %v", codes)
	}
}
