SHELL := /bin/sh
BINARY := bin/pleinmalin

ifneq (,$(wildcard .env))
include .env
export
endif

.PHONY: help dev dev-api dev-web build web-build go-build test test-go test-web check fmt vet typecheck node-check docker run clean

help: ## Show available targets
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-12s %s\n", $$1, $$2}'

dev: ## Run the API and the Vite dev server together
	@$(MAKE) -j2 dev-api dev-web

dev-api: ## Run the Go API (requires DATABASE_URL)
	go run ./cmd/server

dev-web: node-check ## Run the Vite dev server on :5173
	cd web && npm run dev

build: web-build go-build ## Build the SPA and the server binary

web-build: node-check ## Install frontend dependencies and build the SPA
	cd web && npm ci && npm run build

go-build: ## Build a static server binary in bin/
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o $(BINARY) ./cmd/server

test: test-go test-web ## Run every test suite

test-go: ## Run Go tests
	go test ./...

test-web: node-check ## Run frontend unit tests
	cd web && npm test

check: fmt vet typecheck test ## Run formatting, vet, type checking and tests

fmt: ## Fail if Go files are not formatted
	@test -z "$$(gofmt -l cmd internal)" || { echo "gofmt required:"; gofmt -l cmd internal; exit 1; }

vet: ## Run go vet
	go vet ./...

typecheck: node-check ## Type-check the Vue app
	cd web && npm run typecheck

node-check: ## Fail fast when the local Node.js version is too old
	@node -e 'const v = process.versions.node.split(".").map(Number); if (v[0] < 22 || (v[0] === 22 && v[1] < 12)) { console.error("Node 22.12+ is required (see .nvmrc)"); process.exit(1) }'

docker: ## Build the production container image
	docker build -t pleinmalin:dev .

run: ## Run the built binary (expects .env)
	./$(BINARY)

clean: ## Remove build output
	rm -rf bin web/dist
