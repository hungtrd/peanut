// Package openapi embeds the specs and the Swagger UI bundle, so each binary
// can serve its own contract (internal/transport/http/docs).
//
// Every .yaml here is generated from tsp/: hand edits are lost on the next
// make generate-tsp. ui/ holds swagger-ui-dist (Apache-2.0, see ui/NOTICE)
// plus index.html and swagger-initializer.js, which are ours.
package openapi

import "embed"

//go:embed client.yaml admin.yaml
//go:embed ui
var FS embed.FS
