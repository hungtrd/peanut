#!/usr/bin/env bash
# gen-api.sh <std|echo|gin> [outdir]
#
# Generates one package per OpenAPI tag of each module under
# <outdir>/<module>/<tag> (default gen/api) with the strict server for the
# chosen framework. Switching framework is running this again with another
# argument: the package paths stay the same.
set -euo pipefail

fw="${1:?usage: gen-api.sh <std|echo|gin> [outdir]}"
out="${2:-gen/api}"

case "$fw" in
std) server="std-http-server" ;;
echo) server="echo-server" ;;
gin) server="gin-server" ;;
*) echo "unknown framework: $fw" >&2; exit 1 ;;
esac

# module:tag pairs. A new tag goes here, in server.Deps of its module, in
# every adapter under internal/transport/http/server, and in the policy test.
targets=(
	client:users
	client:auth
	admin:users
	admin:roles
)

for t in "${targets[@]}"; do
	module="${t%%:*}"
	tag="${t##*:}"
	dir="$out/$module/$tag"
	mkdir -p "$dir"
	cfg="$(mktemp)"
	cat >"$cfg" <<EOF
package: $tag
output: $dir/gen.go
generate:
  $server: true
  strict-server: true
  models: true
output-options:
  include-tags:
    - $tag
EOF
	go tool oapi-codegen -config "$cfg" "openapi/$module.yaml"
	rm -f "$cfg"
done
echo "generated $fw into $out"
