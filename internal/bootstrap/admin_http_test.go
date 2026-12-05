package bootstrap_test

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"

	"github.com/hungtrd/peanut/internal/appctx"
	"github.com/hungtrd/peanut/internal/bootstrap"
	"github.com/hungtrd/peanut/internal/domain/user"
)

const adminToken = "test-admin-token-0123456789"

var bearer = map[string]string{"Authorization": "Bearer " + adminToken}

func withJSON(h map[string]string) map[string]string {
	out := map[string]string{"Content-Type": "application/json"}
	for k, v := range h {
		out[k] = v
	}
	return out
}

type stubAdminUsers struct {
	mu         sync.Mutex
	lastCaller appctx.Principal
	lastPage   [2]int32
	lastRoles  []string
}

func (s *stubAdminUsers) List(ctx context.Context, page, size int32) (user.ListResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lastCaller, _ = appctx.PrincipalFrom(ctx)
	s.lastPage = [2]int32{page, size}
	return user.ListResult{Items: []user.User{{PublicID: knownID, Email: "k@example.com"}}, Total: 41}, nil
}

func (s *stubAdminUsers) Get(_ context.Context, id uuid.UUID) (user.User, error) {
	if id != knownID {
		return user.User{}, user.ErrNotFound.New("user not found")
	}
	return user.User{PublicID: knownID, Email: "k@example.com"}, nil
}

func (s *stubAdminUsers) Delete(_ context.Context, id uuid.UUID) error {
	if id != knownID {
		return user.ErrNotFound.New("user not found")
	}
	return nil
}

func (s *stubAdminUsers) SetRoles(_ context.Context, id uuid.UUID, codes []string) (user.User, error) {
	s.mu.Lock()
	s.lastRoles = codes
	s.mu.Unlock()
	if id != knownID {
		return user.User{}, user.ErrNotFound.New("user not found")
	}
	return user.User{PublicID: knownID, Email: "k@example.com", Roles: codes}, nil
}

func (s *stubAdminUsers) Roles(context.Context) ([]user.Role, error) {
	return []user.Role{{Code: "admin", Name: "Administrator"}, {Code: "viewer", Name: "Viewer"}}, nil
}

func newAdmin(t *testing.T) (http.Handler, *stubAdminUsers) {
	t.Helper()
	users := &stubAdminUsers{}
	h := bootstrap.AdminHandler(bootstrap.AdminDeps{
		Common: bootstrap.Common{Logger: slog.New(slog.DiscardHandler), MaxBodyBytes: 1024},
		Users:  users, Roles: users,
		Tokens: bootstrap.NewAdminToken(adminToken),
	})
	return h, users
}

func TestAdminHTTP(t *testing.T) {
	adminH := func(t *testing.T) http.Handler { h, _ := newAdmin(t); return h }
	roles := "/api/v1/admin/users/" + knownID.String() + "/roles"

	runErrorCases(t, adminH, []errorCase{
		{"no bearer token", "GET", "/api/v1/admin/users", "", nil, 401, "UNAUTHORIZED"},
		{"wrong bearer token", "GET", "/api/v1/admin/users", "", map[string]string{"Authorization": "Bearer nope"}, 401, "UNAUTHORIZED"},
		{"wrong scheme", "GET", "/api/v1/admin/users", "", map[string]string{"Authorization": "Basic " + adminToken}, 401, "UNAUTHORIZED"},
		{"session cookie means nothing here", "GET", "/api/v1/admin/roles", "", map[string]string{"Cookie": "sid=x"}, 401, "UNAUTHORIZED"},
		{"client route is not on the admin listener", "POST", "/api/v1/users", `{}`, jsonCT, 404, "NOT_FOUND"},
		{"malformed query int", "GET", "/api/v1/admin/users?page=abc", "", bearer, 400, "BAD_REQUEST"},
		{"unknown user", "DELETE", "/api/v1/admin/users/" + uuid.NewString(), "", bearer, 404, "USER_NOT_FOUND"},
		{"set roles: missing roles", "PUT", roles, `{}`, withJSON(bearer), 400, "VALIDATION_ERROR"},
		{"set roles: bad role code", "PUT", roles, `{"roles":["Admin"]}`, withJSON(bearer), 400, "VALIDATION_ERROR"},
		{"set roles: duplicate", "PUT", roles, `{"roles":["admin","admin"]}`, withJSON(bearer), 400, "VALIDATION_ERROR"},
	})

	t.Run("custom rolecode tag reaches the client as field + code + params", func(t *testing.T) {
		h, _ := newAdmin(t)
		rec := serve(h, "PUT", roles, `{"roles":["viewer","has space"]}`, withJSON(bearer))
		d := decodeError(t, rec).Details
		if len(d) != 1 || d[0].Field != "roles[1]" || d[0].Code != "rolecode" || d[0].Params["max"] != "32" {
			t.Fatalf("details: %+v (body %s)", d, rec.Body.String())
		}
	})

	t.Run("list pages, clamps and runs as the admin principal", func(t *testing.T) {
		h, users := newAdmin(t)
		rec := serve(h, "GET", "/api/v1/admin/users?page=3&page_size=500", "", bearer)
		var body struct {
			Total    int64 `json:"total"`
			Page     int32 `json:"page"`
			PageSize int32 `json:"page_size"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &body)
		if rec.Code != 200 || body.Total != 41 || body.Page != 3 || body.PageSize != 100 {
			t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
		}
		if users.lastPage != [2]int32{3, 100} || users.lastCaller.Username != "admin" {
			t.Fatalf("service saw page %v caller %+v", users.lastPage, users.lastCaller)
		}
	})

	t.Run("list without PageParams is page 1 of 20", func(t *testing.T) {
		h, users := newAdmin(t)
		if rec := serve(h, "GET", "/api/v1/admin/users", "", bearer); rec.Code != 200 || users.lastPage != [2]int32{1, 20} {
			t.Fatalf("status %d, service saw page %v", rec.Code, users.lastPage)
		}
	})

	t.Run("set roles passes the codes and returns the user", func(t *testing.T) {
		h, users := newAdmin(t)
		rec := serve(h, "PUT", roles, `{"roles":["viewer","admin"]}`, withJSON(bearer))
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"roles":["viewer","admin"]`) {
			t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
		}
		if !slices.Equal(users.lastRoles, []string{"viewer", "admin"}) {
			t.Fatalf("service got %v", users.lastRoles)
		}
	})

	t.Run("an empty set is allowed and clears", func(t *testing.T) {
		h, users := newAdmin(t)
		if rec := serve(h, "PUT", roles, `{"roles":[]}`, withJSON(bearer)); rec.Code != 200 {
			t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
		}
		if users.lastRoles == nil || len(users.lastRoles) != 0 {
			t.Fatalf("service got %#v", users.lastRoles)
		}
	})

	t.Run("delete returns 204 and roles list the catalogue", func(t *testing.T) {
		h, _ := newAdmin(t)
		if rec := serve(h, "DELETE", "/api/v1/admin/users/"+knownID.String(), "", bearer); rec.Code != 204 || rec.Body.Len() != 0 {
			t.Fatalf("delete: %d %q", rec.Code, rec.Body.String())
		}
		rec := serve(h, "GET", "/api/v1/admin/roles", "", bearer)
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), `{"code":"admin","name":"Administrator"}`) {
			t.Fatalf("roles: %d %s", rec.Code, rec.Body.String())
		}
	})
}
