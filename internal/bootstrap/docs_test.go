package bootstrap_test

import (
	"log/slog"
	"net/http"
	"strings"
	"testing"

	"github.com/hungtrd/peanut/internal/bootstrap"
)

func docsHandlers(swagger bool) map[string]http.Handler {
	common := bootstrap.Common{Logger: slog.New(slog.DiscardHandler), SwaggerUI: swagger}
	auth := bootstrap.NewSessionAuth("k")
	users := &stubAdminUsers{}
	return map[string]http.Handler{
		"client": bootstrap.ClientHandler(bootstrap.ClientDeps{Common: common, Users: &stubClientUsers{}, Authn: auth, Sessions: auth}),
		"admin":  bootstrap.AdminHandler(bootstrap.AdminDeps{Common: common, Users: users, Roles: users, Tokens: bootstrap.NewAdminToken(adminToken)}),
	}
}

func TestDocs(t *testing.T) {
	on := docsHandlers(true)

	t.Run("each module serves only its own spec", func(t *testing.T) {
		for module, other := range map[string]string{"client": "admin", "admin": "client"} {
			h := on[module]
			rec := serve(h, "GET", "/openapi/"+module+".yaml", "", map[string]string{"X-Request-ID": "docs-1"})
			if rec.Code != 200 || !strings.HasPrefix(rec.Header().Get("Content-Type"), "application/yaml") ||
				!strings.Contains(rec.Body.String(), "openapi: 3.0.0") {
				t.Fatalf("%s spec: %d %q", module, rec.Code, rec.Header().Get("Content-Type"))
			}
			// Inside the middleware chain: the request id applies.
			if rec.Header().Get("X-Request-ID") != "docs-1" {
				t.Fatalf("%s spec skipped RequestContext", module)
			}
			rec = serve(h, "GET", "/openapi/"+other+".yaml", "", nil)
			if rec.Code != 404 || errorCode(t, rec) != "NOT_FOUND" {
				t.Fatalf("%s serves %s.yaml: %d %s", module, other, rec.Code, rec.Body.String())
			}
		}
	})

	t.Run("swagger ui points at the module's spec and needs no credential", func(t *testing.T) {
		for _, module := range []string{"client", "admin"} {
			h := on[module]
			if rec := serve(h, "GET", "/swagger-ui", "", nil); rec.Code != http.StatusMovedPermanently || rec.Header().Get("Location") != "/swagger-ui/" {
				t.Fatalf("%s redirect: %d %q", module, rec.Code, rec.Header().Get("Location"))
			}
			if rec := serve(h, "GET", "/swagger-ui/", "", nil); rec.Code != 200 || !strings.Contains(rec.Body.String(), `id="swagger-ui"`) {
				t.Fatalf("%s index: %d", module, rec.Code)
			}
			rec := serve(h, "GET", "/swagger-ui/swagger-initializer.js", "", nil)
			if rec.Code != 200 || !strings.Contains(rec.Body.String(), `url: "/openapi/`+module+`.yaml"`) {
				t.Fatalf("%s initializer: %d %s", module, rec.Code, rec.Body.String())
			}
			if rec := serve(h, "GET", "/swagger-ui/swagger-ui-bundle.js", "", nil); rec.Code != 200 || rec.Body.Len() < 100_000 {
				t.Fatalf("%s bundle: %d len %d", module, rec.Code, rec.Body.Len())
			}
		}
	})

	t.Run("only GET", func(t *testing.T) {
		if rec := serve(on["client"], "POST", "/openapi/client.yaml", "", nil); rec.Code != 404 {
			t.Fatalf("POST spec: %d", rec.Code)
		}
	})

	t.Run("API routes still go to the framework", func(t *testing.T) {
		if rec := serve(on["admin"], "GET", "/api/v1/admin/roles", "", nil); rec.Code != 401 {
			t.Fatalf("admin roles without token: %d", rec.Code)
		}
	})

	t.Run("gate off: nothing is served", func(t *testing.T) {
		for module, h := range docsHandlers(false) {
			for _, path := range []string{"/openapi/client.yaml", "/openapi/admin.yaml", "/swagger-ui", "/swagger-ui/", "/swagger-ui/swagger-initializer.js"} {
				if rec := serve(h, "GET", path, "", nil); rec.Code != 404 || errorCode(t, rec) != "NOT_FOUND" {
					t.Fatalf("%s %s with the gate off: %d", module, path, rec.Code)
				}
			}
		}
	})
}
