# CLAUDE.md — Guidance for Claude Code

This is the project guide for Claude Code working in this repository. Read it before
making changes. Companion files sit alongside it: **AGENTS.md** (vendor-neutral mirror),
**AI_RULES.md** (hard do/don't), **AI_BOOTSTRAP.md** (startup ladder),
**AI_REVIEW.md** (pre-completion checklist), **AI_PROJECT_STRUCTURE.md** (where code
belongs). Deeper reference lives under `docs/`.

## What this repo is

A production-grade **Go service template**. Module `github.com/rundock-dev/go-template`,
Go 1.26, main binary `./cmd/api`. It is a starting point for HTTP services: config,
logging, metrics, Postgres, Redis, a layered request path, background workers, and
graceful shutdown — all wired explicitly.

## Core philosophy

- **Explicit over magic.** No DI framework (no Wire/Dig/FX). No service locator.
- **No global mutable state.** No `init()` side effects. No global logger.
- **Small packages and functions.** One responsibility each.
- **`context.Context` everywhere** it belongs — first argument, propagated down.
- **Errors wrapped with context:** `fmt.Errorf("op: %w", err)`.
- **Structured logging** via `slog` (JSON in prod, text in dev).
- **Interfaces declared by their consumer**, and only when a seam is genuinely needed.

## Architecture in brief

| Layer | Package | Responsibility |
|-------|---------|----------------|
| Entry point | `cmd/api` | Thin `main()`; bootstrap ladder in `run()` |
| Config | `internal/config` | Typed env, single source of truth (only reader of the environment) |
| Logging | `internal/logger` | `slog` JSON (prod) / text (dev) |
| Errors | `internal/apperr` | Typed `Error{Kind,Message,Op,Err}`; `Kind`→HTTP status; user-safe messages |
| Metrics | `internal/metrics` | Own Prometheus registry |
| Database | `internal/database` | pgx pool, no ORM |
| Cache | `internal/redis` | go-redis client |
| Domain | `internal/domain` | Entities; imports no internal package |
| Repository | `internal/repository` | Hand-written SQL over pgx; maps not-found → `apperr.KindNotFound` |
| Service | `internal/service` | Business logic; declares its own repository interfaces |
| Worker | `internal/worker` | `Worker` interface + `Manager` + `Heartbeat` example |
| HTTP | `internal/http` | chi router/server/health/handlers (`package http`, imported as `httpsrv`) |
| Middleware | `internal/http/middleware` | `RequestLogger`, `Metrics` |
| Reusable | `pkg/respond` | Stdlib-only JSON helper; import-safe |

## Layering & the dependency rule

Dependencies point **one direction only**:

```
cmd → internal/http → internal/service → internal/repository → internal/database
```

- `internal/domain` is imported by service and repository but **imports nothing internal**.
- `pkg/*` **imports nothing internal** — it must stay import-safe for external reuse.
- Handlers must **not** contain business logic.
- The HTTP layer must **not** touch the database directly.
- Repositories must **not** contain business logic.

## Bootstrap ladder (cmd/api/main.go → run())

Constructed explicitly, in order, each stage passed to the next:

```
Config → Logger → Metrics → Database → Redis → Repositories → Services →
HTTP → Workers → Graceful shutdown
```

`main()` is thin — it calls `run()` and maps any error to a non-zero exit. Shutdown is
signal-driven (SIGINT/SIGTERM cancel the root context). See **AI_BOOTSTRAP.md** for the
stage-by-stage detail before adding a stage.

## How to add a module (feature)

Follow the layers top to bottom, wiring last:

1. **Migration** — add SQL under `migrations/` (`make migrate-create`).
2. **Domain type** — add the entity in `internal/domain` (no internal imports).
3. **Repository** — add hand-written SQL over pgx in `internal/repository`; map
   not-found to `apperr.KindNotFound`.
4. **Service + interface** — add business logic in `internal/service`; declare the
   repository interface **in the service package** (the consumer owns the contract).
5. **Handler** — add the handler in `internal/http` and register it in `router.go`.
6. **Wiring** — construct the repo → service → handler in `cmd/api/main.go`, following
   the ladder order.
7. **Tests** — unit-test the service; if it touches the DB, add an integration test
   under `test/integration` behind `//go:build integration`.

Run **AI_REVIEW.md** before declaring the work done.

## Forbidden patterns (refuse to introduce)

Uber FX · Dig · Wire · any ORM · global mutable state · panic-based control flow ·
reflection-based DI · magic package `init()` · circular dependencies · business logic
in handlers · DB access from the HTTP layer · reading env outside `internal/config` ·
a global logger. Full imperative list in **AI_RULES.md**.

## Commands

Use the Make targets — do not hand-roll go/docker invocations:

| Task | Target |
|------|--------|
| First-time setup | `make setup` |
| Build binary | `make build` |
| Run locally | `make run` |
| Unit tests | `make test` |
| Integration tests | `make test-integration` |
| Coverage | `make cover` |
| Lint | `make lint` |
| Format | `make fmt` |
| Vet | `make vet` |
| Tidy modules | `make tidy` |
| Build image | `make docker-build` |
| Stack up / down | `make docker-up` / `make docker-down` |
| Migrations | `make migrate-up` / `make migrate-down` / `make migrate-create` |
| Generate (sqlc) | `make sqlc` |
| Install tooling | `make tools` |
| Scaffold project | `make init` |

## Endpoints

`/livez` · `/healthz` · `/readyz` · `/metrics` · `GET /api/v1/users/{id}` ·
`POST /api/v1/users`.

## Where to look next

- `docs/` — architecture, configuration, and error reference.
- **AI_PROJECT_STRUCTURE.md** — the map of where each kind of code belongs.
- **AI_RULES.md** — the hard rules.
