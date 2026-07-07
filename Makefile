# Makefile — build, test, and developer tasks for the Go service template.
#
# Every user-facing target carries a `## description` comment; the default
# `help` target parses those to print the list below. Prefer these targets over
# hand-rolled go/docker invocations so behaviour stays consistent across
# machines and CI.

# ---------------------------------------------------------------------------
# Configuration
# ---------------------------------------------------------------------------

# Binary and image naming.
BINARY  := api
CMD     := ./cmd/api
BIN_DIR := bin
IMAGE   ?= dockrun-dev/go-template:latest

# Database connection string used by the migrate targets. Override on the
# command line, e.g. `make migrate-up DB_DSN=postgres://user:pass@host/db`.
DB_DSN  ?= postgres://postgres:postgres@localhost:5432/app?sslmode=disable

# Directory holding the golang-migrate SQL migration files.
MIGRATIONS_DIR := migrations

# Pinned tool versions — bump deliberately; never float on @latest in CI.
GOLANGCI_LINT_VERSION := v1.64.8
SQLC_VERSION          := v1.28.0
MIGRATE_VERSION       := v4.18.2
GOVULNCHECK_VERSION   := v1.1.4
GORELEASER_VERSION    := v2.5.0

# Toolchain and a predictable shell.
GO    ?= go
SHELL := /usr/bin/env bash

# Running `make` with no target prints the help.
.DEFAULT_GOAL := help

# ---------------------------------------------------------------------------
# Help
# ---------------------------------------------------------------------------

.PHONY: help
help: ## Show this help.
	@awk 'BEGIN {FS = ":.*## "; printf "\nUsage:\n  make \033[36m<target>\033[0m\n\nTargets:\n"} /^[a-zA-Z0-9_-]+:.*?## / {printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

# ---------------------------------------------------------------------------
# Setup & tooling
# ---------------------------------------------------------------------------

.PHONY: setup
setup: tools ## First-time setup: install tools, download modules, seed .env.
	$(GO) mod download
	@if [ ! -f .env ] && [ -f .env.example ]; then \
		cp .env.example .env && echo "created .env from .env.example"; \
	fi

.PHONY: tools
tools: ## Install pinned CLI tools (golangci-lint, sqlc, migrate, govulncheck, goreleaser).
	$(GO) install github.com/golangci/golangci-lint/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)
	$(GO) install github.com/sqlc-dev/sqlc/cmd/sqlc@$(SQLC_VERSION)
	$(GO) install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@$(MIGRATE_VERSION)
	$(GO) install golang.org/x/vuln/cmd/govulncheck@$(GOVULNCHECK_VERSION)
	$(GO) install github.com/goreleaser/goreleaser/v2@$(GORELEASER_VERSION)

.PHONY: init
init: ## Rename the module for a new project (runs scripts/init.sh).
	./scripts/init.sh

# ---------------------------------------------------------------------------
# Build & run
# ---------------------------------------------------------------------------

.PHONY: build
build: ## Build the api binary into bin/.
	$(GO) build -o $(BIN_DIR)/$(BINARY) $(CMD)

.PHONY: run
run: ## Run the service locally with `go run`.
	$(GO) run $(CMD)

# ---------------------------------------------------------------------------
# Test & quality
# ---------------------------------------------------------------------------

.PHONY: test
test: ## Run unit tests with the race detector and atomic coverage.
	$(GO) test -race -covermode=atomic ./...

.PHONY: test-integration
test-integration: ## Run integration tests (needs Docker); uses the `integration` build tag.
	$(GO) test -tags=integration ./test/...

.PHONY: cover
cover: ## Produce coverage.out and print the coverage summary.
	$(GO) test -race -covermode=atomic -coverprofile=coverage.out ./...
	$(GO) tool cover -func=coverage.out
	@echo "For a browsable report run: go tool cover -html=coverage.out"

.PHONY: lint
lint: ## Run golangci-lint across the module.
	golangci-lint run

.PHONY: fmt
fmt: ## Format code: gofmt -w, plus goimports if it is installed.
	gofmt -w .
	@if command -v goimports >/dev/null 2>&1; then \
		goimports -w .; \
	else \
		echo "goimports not found; run 'make tools' to install it (falling back to gofmt only)"; \
	fi

.PHONY: vet
vet: ## Run go vet across the module.
	$(GO) vet ./...

.PHONY: tidy
tidy: ## Tidy go.mod / go.sum.
	$(GO) mod tidy

.PHONY: vuln
vuln: ## Scan for known vulnerabilities with govulncheck.
	govulncheck ./...

# ---------------------------------------------------------------------------
# Docker
# ---------------------------------------------------------------------------

.PHONY: docker-build
docker-build: ## Build the Docker image (override the tag with IMAGE=...).
	docker build -t $(IMAGE) .

.PHONY: docker-up
docker-up: ## Start the full stack (app + postgres + redis) in the background.
	docker compose up -d

.PHONY: docker-down
docker-down: ## Stop the stack and remove its containers.
	docker compose down

# ---------------------------------------------------------------------------
# Database migrations (golang-migrate)
# ---------------------------------------------------------------------------

.PHONY: migrate-up
migrate-up: ## Apply all pending up migrations against DB_DSN.
	migrate -path $(MIGRATIONS_DIR) -database "$(DB_DSN)" up

.PHONY: migrate-down
migrate-down: ## Roll back the most recent migration.
	migrate -path $(MIGRATIONS_DIR) -database "$(DB_DSN)" down 1

.PHONY: migrate-create
migrate-create: ## Create a new migration pair: make migrate-create name=add_users.
	@if [ -z "$(name)" ]; then \
		echo "usage: make migrate-create name=<migration_name>"; exit 1; \
	fi
	migrate create -ext sql -dir $(MIGRATIONS_DIR) -seq $(name)

# ---------------------------------------------------------------------------
# Code generation
# ---------------------------------------------------------------------------

.PHONY: sqlc
sqlc: ## Generate type-safe SQL code from sqlc.yaml.
	sqlc generate
