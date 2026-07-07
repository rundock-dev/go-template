# AGENTS.md — Guidance for AI coding agents

Vendor-neutral guide for any AI coding agent (Cursor, Codex, Gemini, Windsurf, and
others). It **mirrors CLAUDE.md**; if you are Claude Code, read that instead. Companion
files: **AI_RULES.md**, **AI_BOOTSTRAP.md**, **AI_REVIEW.md**, **AI_PROJECT_STRUCTURE.md**.
Deeper reference lives under `docs/`.

## What this repo is

A production-grade **Go service template**. Module `github.com/rundock-dev/go-template`,
Go 1.26, main binary `./cmd/api`. It provides an explicitly wired HTTP service: config,
logging, metrics, Postgres, Redis, a layered request path, background workers, and
graceful shutdown.

## Core philosophy

- **Explicit over magic.** No DI framework (no Wire/Dig/FX). No service locator.
- **No global mutable state.** No `init()` side effects. No global logger.
- **Small packages and functions**, one responsibility each.
- **`context.Context` everywhere** it belongs — first argument, propagated down.
- **Errors wrapped with context:** `fmt.Errorf("op: %w", err)`.
- **Structured logging** via `slog` (JSON in prod, text in dev).
- **Interfaces declared by their consumer**, only when a seam is genuinely needed.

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
- `pkg/*` **imports nothing internal** — keep it import-safe for external reuse.
- Handlers must **not** contain business logic.
- The HTTP layer must **not** touch the database directly.
- Repositories must **not** contain business logic.

## Bootstrap ladder (cmd/api/main.go → run())

Each stage is constructed explicitly and passed to the next:

```
Config → Logger → Metrics → Database → Redis → Repositories → Services →
HTTP → Workers → Graceful shutdown
```

`main()` is thin; it delegates to `run()` and maps any error to a non-zero exit.
Shutdown is signal-driven (SIGINT/SIGTERM cancel the root context). See
**AI_BOOTSTRAP.md** before adding a stage.

## How to add a module (feature)

Work down the layers, wire last:

1. **Migration** in `migrations/` (`make migrate-create`).
2. **Domain type** in `internal/domain` (no internal imports).
3. **Repository** in `internal/repository` — hand-written SQL over pgx; not-found →
   `apperr.KindNotFound`.
4. **Service + interface** in `internal/service` — declare the repository interface in
   the service package (consumer owns the contract).
5. **Handler** in `internal/http`, registered in `router.go`.
6. **Wiring** in `cmd/api/main.go`, following the ladder order.
7. **Tests** — unit-test the service; DB-touching code gets an integration test under
   `test/integration` behind `//go:build integration`.

Run **AI_REVIEW.md** before declaring the work done.

## Forbidden patterns (refuse to introduce)

Uber FX · Dig · Wire · any ORM · global mutable state · panic-based control flow ·
reflection-based DI · magic package `init()` · circular dependencies · business logic
in handlers · DB access from the HTTP layer · reading env outside `internal/config` ·
a global logger. Full imperative list in **AI_RULES.md**.

## Commands (Make targets — prefer these)

`setup` · `build` · `run` · `test` · `test-integration` · `cover` · `lint` · `fmt` ·
`vet` · `tidy` · `docker-build` · `docker-up` · `docker-down` · `migrate-up` ·
`migrate-down` · `migrate-create` · `sqlc` · `tools` · `init`.

## Endpoints

`/livez` · `/healthz` · `/readyz` · `/metrics` · `GET /api/v1/users/{id}` ·
`POST /api/v1/users`.
