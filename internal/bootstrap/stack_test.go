package bootstrap_test

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"testing"

	"github.com/hungtrd/peanut/internal/bootstrap"
	"github.com/hungtrd/peanut/internal/store/storetest"
	"github.com/hungtrd/peanut/internal/transport/http/server"
)

// TestStack runs the real wiring of both modules (framework from the build
// tag, store from the loop) against Postgres: the six combinations of the
// matrix, each through the client and the admin listener.
func TestStack(t *testing.T) {
	pool := storetest.StartPostgres(t)

	for _, store := range []string{"sqlc", "gorm"} {
		t.Run(server.Framework+"+"+store, func(t *testing.T) {
			storetest.Reset(t, pool)
			app, err := bootstrap.New(pool, bootstrap.Config{Store: store, SessionKey: "k", AdminToken: adminToken},
				slog.New(slog.DiscardHandler))
			if err != nil {
				t.Fatal(err)
			}
			client, admin := app.ClientHandler(), app.AdminHandler()

			// Client: sign up, conflict, read back.
			rec := serve(client, "POST", "/api/v1/users", `{"email":"s@example.com","display_name":"S"}`, jsonCT)
			if rec.Code != http.StatusCreated {
				t.Fatalf("create: %d %s", rec.Code, rec.Body.String())
			}
			var created struct {
				ID string `json:"id"`
			}
			_ = json.Unmarshal(rec.Body.Bytes(), &created)
			if rec := serve(client, "POST", "/api/v1/users", `{"email":"s@example.com","display_name":"again"}`, jsonCT); rec.Code != 409 || errorCode(t, rec) != "USER_EMAIL_TAKEN" {
				t.Fatalf("duplicate: %d %s", rec.Code, rec.Body.String())
			}

			// Admin: grant roles; an unknown role is refused and changes nothing.
			roles := "/api/v1/admin/users/" + created.ID + "/roles"
			if rec := serve(admin, "PUT", roles, `{"roles":["viewer","admin"]}`, withJSON(bearer)); rec.Code != 200 {
				t.Fatalf("set roles: %d %s", rec.Code, rec.Body.String())
			}
			rec = serve(admin, "PUT", roles, `{"roles":["ghost"]}`, withJSON(bearer))
			if body := decodeError(t, rec); rec.Code != 400 || body.Code != "ROLE_UNKNOWN" || len(body.Details) != 1 ||
				body.Details[0].Field != "roles" || body.Details[0].Code != "exists" || body.Details[0].Params["value"] != "ghost" {
				t.Fatalf("unknown role: %d %s", rec.Code, rec.Body.String())
			}

			// The client sees what the admin granted.
			rec = serve(client, "GET", "/api/v1/users/"+created.ID, "", nil)
			if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"roles":["admin","viewer"]`) {
				t.Fatalf("get: %d %s", rec.Code, rec.Body.String())
			}
			if rec := serve(client, "GET", "/api/v1/users/"+created.ID+"/avatar", "", nil); rec.Code != 200 || !strings.HasPrefix(rec.Body.String(), "\x89PNG") {
				t.Fatalf("avatar: %d", rec.Code)
			}

			rec = serve(admin, "GET", "/api/v1/admin/users", "", bearer)
			if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"total":1`) {
				t.Fatalf("list: %d %s", rec.Code, rec.Body.String())
			}
			rec = serve(admin, "GET", "/api/v1/admin/roles", "", bearer)
			if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"total":2`) {
				t.Fatalf("roles: %d %s", rec.Code, rec.Body.String())
			}

			if rec := serve(admin, "DELETE", "/api/v1/admin/users/"+created.ID, "", bearer); rec.Code != 204 {
				t.Fatalf("delete: %d %s", rec.Code, rec.Body.String())
			}
			if rec := serve(client, "GET", "/api/v1/users/"+created.ID, "", nil); rec.Code != 404 {
				t.Fatalf("get after delete: %d %s", rec.Code, rec.Body.String())
			}
		})
	}
}
