// Package archtest pins the boundaries that make the framework and the store
// swappable. It reads imports with go list under every adapter's build tags,
// so a leak is caught whichever variant gen/api currently holds.
package archtest

import (
	"os/exec"
	"strings"
	"testing"
)

const module = "github.com/hungtrd/peanut"

type rule struct {
	// from matches importing packages by module-relative prefix.
	from []string
	// except exempts module-relative prefixes from the rule.
	except []string
	// deny matches imported paths by full prefix.
	deny []string
	why  string
}

var (
	frameworks = []string{"github.com/labstack/echo", "github.com/gin-gonic/gin"}
	dbLibs     = []string{"github.com/jackc/pgx", "gorm.io/", module + "/gen/sqlc"}
)

var rules = []rule{
	{
		from: []string{""},
		// gen/api is the generated seam: its wrappers import the framework, so
		// the handlers depend on it transitively but never name it in source.
		except: []string{"internal/transport/http/server", "gen/api/"},
		deny:   frameworks,
		why:    "only the adapter in internal/transport/http/server may know the HTTP framework",
	},
	{
		from:   []string{""},
		except: []string{"internal/store/sqlcstore", "gen/sqlc"},
		deny:   []string{module + "/gen/sqlc"},
		why:    "only sqlcstore may use the sqlc queries",
	},
	{
		from:   []string{""},
		except: []string{"internal/store/gormstore"},
		deny:   []string{"gorm.io/"},
		why:    "only gormstore may use gorm",
	},
	{
		from: []string{"internal/domain/"},
		deny: append(append([]string{"net/http", module + "/gen/", module + "/internal/transport", module + "/internal/store"}, frameworks...), dbLibs...),
		why:  "the domain knows neither HTTP nor the database library; it reaches both through its ports",
	},
	{
		from: []string{"internal/transport/"},
		deny: append([]string{module + "/internal/store"}, dbLibs...),
		why:  "transport never touches the database",
	},
	{
		from: []string{"pkg/"},
		deny: []string{module + "/internal/"},
		why:  "pkg/ holds standalone libraries",
	},
	{
		from: []string{""},
		deny: []string{module + "/internal/store/storetest"},
		why:  "storetest is for _test.go files only",
	},
}

func TestBoundaries(t *testing.T) {
	for _, tags := range []string{"", "echo", "gin"} {
		args := []string{"list", "-f", `{{.ImportPath}}{{range .Imports}} {{.}}{{end}}`}
		if tags != "" {
			args = append(args, "-tags", tags)
		}
		out, err := exec.Command("go", append(args, module+"/...")...).Output()
		if err != nil {
			t.Fatalf("go list (tags %q): %v", tags, err)
		}
		for line := range strings.SplitSeq(strings.TrimSpace(string(out)), "\n") {
			fields := strings.Fields(line)
			pkg := strings.TrimPrefix(strings.TrimPrefix(fields[0], module), "/")
			for _, imp := range fields[1:] {
				for _, r := range rules {
					if applies(r, pkg) && hasPrefix(imp, r.deny) {
						t.Errorf("[tags %q] %s imports %s: %s", tags, pkg, imp, r.why)
					}
				}
			}
		}
	}
}

func applies(r rule, pkg string) bool {
	return hasPrefix(pkg, r.from) && !hasPrefix(pkg, r.except)
}

func hasPrefix(s string, prefixes []string) bool {
	for _, p := range prefixes {
		if strings.HasPrefix(s, p) {
			return true
		}
	}
	return false
}
