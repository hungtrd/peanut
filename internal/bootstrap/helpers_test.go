package bootstrap_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// The HTTP tests run unchanged whichever adapter is compiled in
// (go test -tags echo / -tags gin / no tag). A difference between frameworks
// shows up as a failure.

var jsonCT = map[string]string{"Content-Type": "application/json"}

type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.b.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.b.String()
}

// serve runs one request synchronously, so the access log line exists once
// it returns.
func serve(h http.Handler, method, target, body string, hdr map[string]string) *httptest.ResponseRecorder {
	var r io.Reader
	if body != "" {
		r = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, target, r)
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

type errorBody struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Params  map[string]string `json:"params"`
	Details []struct {
		Field  string            `json:"field"`
		Code   string            `json:"code"`
		Params map[string]string `json:"params"`
	} `json:"details"`
	RequestID string `json:"request_id"`
}

func decodeError(t *testing.T, rec *httptest.ResponseRecorder) errorBody {
	t.Helper()
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Fatalf("error body is not JSON (Content-Type %q): %q", ct, rec.Body.String())
	}
	var body errorBody
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode error body %q: %v", rec.Body.String(), err)
	}
	return body
}

func errorCode(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	return decodeError(t, rec).Code
}

type errorCase struct {
	name         string
	method, path string
	body         string
	hdr          map[string]string
	status       int
	code         string
}

func runErrorCases(t *testing.T, h func(t *testing.T) http.Handler, cases []errorCase) {
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := serve(h(t), tc.method, tc.path, tc.body, tc.hdr)
			if rec.Code != tc.status {
				t.Fatalf("status = %d, want %d; body %q", rec.Code, tc.status, rec.Body.String())
			}
			body := decodeError(t, rec)
			if body.Code != tc.code {
				t.Fatalf("code = %q, want %q", body.Code, tc.code)
			}
			if body.Message == "" || body.RequestID == "" || body.RequestID != rec.Header().Get("X-Request-ID") {
				t.Fatalf("message %q, request_id %q (header %q)", body.Message, body.RequestID, rec.Header().Get("X-Request-ID"))
			}
			if strings.Contains(rec.Body.String(), "hunter2") || strings.Contains(rec.Body.String(), "blew up") {
				t.Fatalf("internal detail leaked: %q", rec.Body.String())
			}
		})
	}
}
