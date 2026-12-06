package policy_test

import (
	"reflect"
	"testing"

	adminroles "github.com/hungtrd/peanut/gen/api/admin/roles"
	adminusers "github.com/hungtrd/peanut/gen/api/admin/users"
	clientauth "github.com/hungtrd/peanut/gen/api/client/auth"
	clientusers "github.com/hungtrd/peanut/gen/api/client/users"
	"github.com/hungtrd/peanut/internal/transport/http/policy"
)

// The method names of the generated strict interfaces are the operation ids
// the strict middleware receives, whatever framework the code was generated
// for. Each module's rule map must cover its operations exactly.
func TestEveryOperationIsClassified(t *testing.T) {
	modules := []struct {
		name   string
		rules  map[string]policy.Rule
		ifaces []reflect.Type
	}{
		{"client", policy.Client, []reflect.Type{
			reflect.TypeFor[clientusers.StrictServerInterface](),
			reflect.TypeFor[clientauth.StrictServerInterface](),
		}},
		{"admin", policy.Admin, []reflect.Type{
			reflect.TypeFor[adminusers.StrictServerInterface](),
			reflect.TypeFor[adminroles.StrictServerInterface](),
		}},
	}
	for _, m := range modules {
		known := map[string]bool{}
		for _, iface := range m.ifaces {
			for i := range iface.NumMethod() {
				op := iface.Method(i).Name
				known[op] = true
				if _, ok := m.rules[op]; !ok {
					t.Errorf("%s: operation %s has no rule", m.name, op)
				}
			}
		}
		for op := range m.rules {
			if !known[op] {
				t.Errorf("%s: rule for %s, which no operation is called", m.name, op)
			}
		}
	}
}
