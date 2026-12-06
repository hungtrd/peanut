#!/usr/bin/env bash
# test-matrix.sh [test args...]
#
# For each framework: regenerate gen/api with that generator, then vet and test
# the whole module with the matching build tag. Nothing else changes between
# rounds: switching framework must not need more. Leaves gen/api on std.
set -euo pipefail
cd "$(dirname "$0")/.."

# Two test binaries starting the testcontainers reaper at once race on it.
# storetest terminates its containers in t.Cleanup, so the reaper is not needed.
export TESTCONTAINERS_RYUK_DISABLED=true

restore() { ./scripts/gen-api.sh std >/dev/null; }
trap restore EXIT

for fw in std echo gin; do
	tag=""
	[ "$fw" != std ] && tag="-tags=$fw"
	echo "=================== $fw"
	./scripts/gen-api.sh "$fw" >/dev/null
	go vet $tag ./...
	go test $tag -race -count=1 "$@" ./...
done
