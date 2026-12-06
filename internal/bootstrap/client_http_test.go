package bootstrap_test

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/hungtrd/peanut/internal/appctx"
	"github.com/hungtrd/peanut/internal/bootstrap"
	"github.com/hungtrd/peanut/internal/domain/user"
	"github.com/hungtrd/peanut/internal/transport/http/server"
)

var knownID = uuid.MustParse("0190a5b4-0000-7000-8000-000000000001")

type stubClientUsers struct {
	mu         sync.Mutex
	lastReqID  string
	lastCaller appctx.Principal
	// retained, when set, makes Avatar keep using its ctx after returning.
	retained *sync.WaitGroup
}

func (s *stubClientUsers) record(ctx context.Context) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lastReqID = appctx.RequestID(ctx)
	s.lastCaller, _ = appctx.PrincipalFrom(ctx)
}

func (s *stubClientUsers) Create(ctx context.Context, p user.CreateParams) (user.User, error) {
	s.record(ctx)
	switch p.Email {
	case "taken@example.com":
		return user.User{}, user.ErrEmailTaken.New("email already registered").WithParams(map[string]string{"email": p.Email})
	case "boom@example.com":
		return user.User{}, errors.New("dial tcp: password=hunter2")
	case "panic@example.com":
		panic("handler blew up")
	}
	return user.User{PublicID: knownID, Email: p.Email, DisplayName: p.DisplayName,
		CreatedAt: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)}, nil
}

func (s *stubClientUsers) Get(ctx context.Context, id uuid.UUID) (user.User, error) {
	s.record(ctx)
	if id != knownID {
		return user.User{}, user.ErrNotFound.New("user not found")
	}
	return user.User{PublicID: knownID, Email: "k@example.com", DisplayName: "K"}, nil
}

func (s *stubClientUsers) Avatar(ctx context.Context, id uuid.UUID) ([]byte, error) {
	s.record(ctx)
	if s.retained != nil {
		// What database/sql does with a query's context: a goroutine keeps
		// watching it after the call has returned.
		s.retained.Add(1)
		go func() {
			defer s.retained.Done()
			for range 50 {
				_ = ctx.Err()
				_ = appctx.RequestID(ctx)
				time.Sleep(100 * time.Microsecond)
			}
		}()
	}
	return []byte("\x89PNG-fake"), nil
}

type clientHarness struct {
	h     http.Handler
	users *stubClientUsers
	auth  *bootstrap.SessionAuth
	logs  *syncBuffer
}

func newClient(t *testing.T) *clientHarness {
	t.Helper()
	logs := &syncBuffer{}
	users := &stubClientUsers{}
	auth := bootstrap.NewSessionAuth("test-key")
	h := bootstrap.ClientHandler(bootstrap.ClientDeps{
		Common: bootstrap.Common{Logger: slog.New(slog.NewJSONHandler(logs, nil)), MaxBodyBytes: 1024},
		Users:  users, Authn: auth, Sessions: auth,
	})
	return &clientHarness{h: h, users: users, auth: auth, logs: logs}
}

func (c *clientHarness) do(method, target, body string, hdr map[string]string) *httptest.ResponseRecorder {
	return serve(c.h, method, target, body, hdr)
}

func (c *clientHarness) sessionCookie(t *testing.T) string {
	t.Helper()
	tok, err := c.auth.Login(context.Background(), "alice", "secret")
	if err != nil {
		t.Fatal(err)
	}
	return bootstrap.SessionCookieName + "=" + tok
}

func TestClientHTTP(t *testing.T) {
	t.Logf("framework: %s", server.Framework)
	form := map[string]string{"Content-Type": "application/x-www-form-urlencoded"}

	runErrorCases(t, func(t *testing.T) http.Handler { return newClient(t).h }, []errorCase{
		{"malformed path uuid", "GET", "/api/v1/users/not-a-uuid", "", nil, 400, "BAD_REQUEST"},
		{"malformed JSON body", "POST", "/api/v1/users", `{"email":`, jsonCT, 400, "BAD_REQUEST"},
		{"JSON body without content type", "POST", "/api/v1/users", `{"email":"a@example.com","display_name":"A"}`, nil, 415, "UNSUPPORTED_MEDIA_TYPE"},
		{"body over the limit", "POST", "/api/v1/users", `{"email":"` + strings.Repeat("a", 2000) + `"}`, jsonCT, 413, "PAYLOAD_TOO_LARGE"},
		{"validation: missing and bad fields", "POST", "/api/v1/users", `{"email":"nope"}`, jsonCT, 400, "VALIDATION_ERROR"},
		{"domain not found", "GET", "/api/v1/users/" + uuid.NewString(), "", nil, 404, "USER_NOT_FOUND"},
		{"domain conflict", "POST", "/api/v1/users", `{"email":"taken@example.com","display_name":"T"}`, jsonCT, 409, "USER_EMAIL_TAKEN"},
		{"unclassified error does not leak", "POST", "/api/v1/users", `{"email":"boom@example.com","display_name":"B"}`, jsonCT, 500, "INTERNAL_ERROR"},
		{"panic in handler", "POST", "/api/v1/users", `{"email":"panic@example.com","display_name":"P"}`, jsonCT, 500, "INTERNAL_ERROR"},
		{"unknown route", "GET", "/api/v1/nope", "", nil, 404, "NOT_FOUND"},
		{"wrong method on a known path", "PUT", "/api/v1/users", "", nil, 404, "NOT_FOUND"},
		{"admin route is not on the client listener", "GET", "/api/v1/admin/users", "", nil, 404, "NOT_FOUND"},
		{"policy: me needs a session", "GET", "/api/v1/auth/me", "", nil, 401, "UNAUTHORIZED"},
		{"policy: forged cookie is no session", "GET", "/api/v1/auth/me", "", map[string]string{"Cookie": "sid=YWxpY2U.forged"}, 401, "UNAUTHORIZED"},
		{"login: wrong password", "POST", "/api/v1/auth/login", "username=alice&password=nope", form, 401, "UNAUTHORIZED"},
		{"login: missing field", "POST", "/api/v1/auth/login", "username=alice", form, 400, "VALIDATION_ERROR"},
	})

	t.Run("validation details name the JSON fields and tags", func(t *testing.T) {
		rec := newClient(t).do("POST", "/api/v1/users", `{"email":"nope"}`, jsonCT)
		got := map[string]string{}
		for _, d := range decodeError(t, rec).Details {
			got[d.Field] = d.Code
		}
		if got["email"] != "email" || got["display_name"] != "required" {
			t.Fatalf("details = %v", got)
		}
	})

	t.Run("error body: code, English message, params and the request id", func(t *testing.T) {
		rec := newClient(t).do("POST", "/api/v1/users", `{"email":"taken@example.com","display_name":"T"}`, withJSON(map[string]string{"X-Request-ID": "req-409"}))
		want := `{"code":"USER_EMAIL_TAKEN","message":"email already registered","params":{"email":"taken@example.com"},"request_id":"req-409"}`
		if got := strings.TrimSpace(rec.Body.String()); rec.Code != 409 || got != want {
			t.Fatalf("status %d body\n got %s\nwant %s", rec.Code, got, want)
		}
	})

	t.Run("a 500 says nothing but its code and the request id", func(t *testing.T) {
		rec := newClient(t).do("POST", "/api/v1/users", `{"email":"boom@example.com","display_name":"B"}`, withJSON(map[string]string{"X-Request-ID": "req-500"}))
		want := `{"code":"INTERNAL_ERROR","message":"internal server error","request_id":"req-500"}`
		if got := strings.TrimSpace(rec.Body.String()); rec.Code != 500 || got != want {
			t.Fatalf("status %d body\n got %s\nwant %s", rec.Code, got, want)
		}
	})

	t.Run("create returns 201 with the typed body", func(t *testing.T) {
		rec := newClient(t).do("POST", "/api/v1/users", `{"email":"new@example.com","display_name":"N"}`, jsonCT)
		if rec.Code != 201 {
			t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
		}
		// Field order is dto.User's, which follows the spec.
		want := `{"id":"` + knownID.String() +
			`","email":"new@example.com","display_name":"N","roles":[],"created_at":"2026-01-02T03:04:05Z"}`
		if got := strings.TrimSpace(rec.Body.String()); got != want {
			t.Fatalf("body\n got %s\nwant %s", got, want)
		}
	})

	t.Run("binary response keeps its content type and bytes", func(t *testing.T) {
		rec := newClient(t).do("GET", "/api/v1/users/"+knownID.String()+"/avatar", "", nil)
		if rec.Code != 200 || rec.Header().Get("Content-Type") != "image/png" || rec.Body.String() != "\x89PNG-fake" {
			t.Fatalf("status %d type %q body %q", rec.Code, rec.Header().Get("Content-Type"), rec.Body.String())
		}
	})

	t.Run("login redirects and sets a usable session cookie", func(t *testing.T) {
		c := newClient(t)
		rec := c.do("POST", "/api/v1/auth/login", url.Values{"username": {"alice"}, "password": {"secret"}}.Encode(), form)
		if rec.Code != 302 || rec.Header().Get("Location") != "/" {
			t.Fatalf("status %d location %q", rec.Code, rec.Header().Get("Location"))
		}
		cookies := rec.Result().Cookies()
		if len(cookies) != 1 || cookies[0].Name != "sid" || !cookies[0].HttpOnly {
			t.Fatalf("cookies: %+v", cookies)
		}
		me := c.do("GET", "/api/v1/auth/me", "", map[string]string{"Cookie": "sid=" + cookies[0].Value})
		if me.Code != 200 || !strings.Contains(me.Body.String(), `"username":"alice"`) {
			t.Fatalf("me: %d %s", me.Code, me.Body.String())
		}
	})

	t.Run("the handler sees the session principal", func(t *testing.T) {
		c := newClient(t)
		c.do("GET", "/api/v1/users/"+knownID.String(), "", map[string]string{"Cookie": c.sessionCookie(t)})
		if c.users.lastCaller.Username != "alice" {
			t.Fatalf("principal in handler ctx = %+v", c.users.lastCaller)
		}
	})

	t.Run("request id: caller's id reaches the handler and comes back", func(t *testing.T) {
		c := newClient(t)
		rec := c.do("GET", "/api/v1/users/"+knownID.String(), "", map[string]string{"X-Request-ID": "req-123"})
		if rec.Header().Get("X-Request-ID") != "req-123" || c.users.lastReqID != "req-123" {
			t.Fatalf("header %q, handler saw %q", rec.Header().Get("X-Request-ID"), c.users.lastReqID)
		}
	})

	// gin pools *gin.Context and its strict server hands that object to the
	// handler as ctx. A library that keeps the ctx after the call (database/sql
	// does) then reads a Context gin has already handed to the next request.
	// Under -race this fails unless the adapter passes a copy.
	t.Run("a context kept after the request is not reused by the next one", func(t *testing.T) {
		c := newClient(t)
		c.users.retained = &sync.WaitGroup{}
		for range 30 {
			if rec := c.do("GET", "/api/v1/users/"+knownID.String()+"/avatar", "", nil); rec.Code != 200 {
				t.Fatalf("status %d", rec.Code)
			}
		}
		c.users.retained.Wait()
	})

	t.Run("access log names the operation and the final status", func(t *testing.T) {
		c := newClient(t)
		c.do("GET", "/api/v1/users/"+knownID.String(), "", nil)
		c.do("POST", "/api/v1/users", `{"email":"panic@example.com","display_name":"P"}`, jsonCT)
		logs := c.logs.String()
		for _, want := range []string{
			`"operation_id":"UsersGet","http.response.status_code":200`,
			`"operation_id":"UsersCreate","http.response.status_code":500`,
		} {
			if !strings.Contains(logs, want) {
				t.Fatalf("access log lacks %s:\n%s", want, logs)
			}
		}
	})
}
