FW ?= std
STORE ?= sqlc
TAGS := $(if $(filter-out std,$(FW)),-tags=$(FW),)
TSP := tsp/node_modules/.bin/tsp
MODULES := client admin

.PHONY: generate generate-tsp generate-api generate-sql vet test matrix up down run-client run-admin

generate: generate-api generate-sql

# One OpenAPI file per module: tsp/<module>/main.tsp -> openapi/<module>.yaml.
generate-tsp:
	@for m in $(MODULES); do $(TSP) compile tsp/$$m/main.tsp --output-dir . || exit 1; done

# FW=std|echo|gin picks the oapi-codegen generator; the package paths do not change.
generate-api: generate-tsp
	./scripts/gen-api.sh $(FW)

generate-sql:
	sqlc generate

vet:
	go vet $(TAGS) ./...

test:
	TESTCONTAINERS_RYUK_DISABLED=true go test $(TAGS) -race -count=1 ./...

# Regenerate and test under every framework; ends on std.
matrix:
	./scripts/test-matrix.sh

up:
	docker compose up -d

down:
	docker compose down

# make run-client FW=gin STORE=gorm  (after make up; migrates on start)
run-client:
	./scripts/gen-api.sh $(FW) >/dev/null
	MIGRATE=1 STORE=$(STORE) go run $(TAGS) ./cmd/client

# make run-admin ADMIN_TOKEN=... (at least 16 characters)
run-admin:
	./scripts/gen-api.sh $(FW) >/dev/null
	MIGRATE=1 STORE=$(STORE) ADMIN_TOKEN=$(ADMIN_TOKEN) go run $(TAGS) ./cmd/admin
