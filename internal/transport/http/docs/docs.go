// Package docs serves a module's OpenAPI spec and the Swagger UI from the
// files embedded in package openapi. It is plain net/http and sits innermost
// in the module's middleware chain: request id, logging and recovery apply,
// but the strict server and the route policy do not, since these are not
// operations of the spec.
//
// Turn it off in production (SWAGGER_UI=0): the spec holds no secret, but it
// maps the whole attack surface.
package docs

import (
	"bytes"
	"fmt"
	"io/fs"
	"net/http"
	"time"

	"github.com/hungtrd/peanut/openapi"
)

// Middleware answers GET /openapi/<spec>, GET /swagger-ui and
// GET /swagger-ui/... and hands every other request to next. Only this
// module's spec is served: another module's spec name falls through to next,
// which answers 404 like for any unknown route.
func Middleware(spec string) (func(http.Handler) http.Handler, error) {
	raw, err := openapi.FS.ReadFile(spec)
	if err != nil {
		return nil, fmt.Errorf("docs: no embedded spec %q: %w", spec, err)
	}
	ui, err := fs.Sub(openapi.FS, "ui")
	if err != nil {
		return nil, fmt.Errorf("docs: open ui: %w", err)
	}
	initJS, err := fs.ReadFile(ui, "swagger-initializer.js")
	if err != nil {
		return nil, fmt.Errorf("docs: read initializer: %w", err)
	}
	specURL := "/openapi/" + spec
	initJS = bytes.ReplaceAll(initJS, []byte("__SPEC_URL__"), []byte(specURL))
	// Embedded files carry no modification time; the start time at least
	// gives conditional requests something stable.
	started := time.Now()

	return func(next http.Handler) http.Handler {
		mux := http.NewServeMux()
		mux.Handle("/", next)
		mux.HandleFunc("GET "+specURL, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/yaml")
			http.ServeContent(w, r, spec, started, bytes.NewReader(raw))
		})
		mux.HandleFunc("GET /swagger-ui", func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "/swagger-ui/", http.StatusMovedPermanently)
		})
		mux.HandleFunc("GET /swagger-ui/swagger-initializer.js", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			http.ServeContent(w, r, "swagger-initializer.js", started, bytes.NewReader(initJS))
		})
		mux.Handle("GET /swagger-ui/", http.StripPrefix("/swagger-ui/", http.FileServerFS(ui)))
		return mux
	}, nil
}
