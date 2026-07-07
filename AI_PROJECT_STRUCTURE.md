# AI_PROJECT_STRUCTURE.md — Where code belongs

A map for placing new code. When in doubt, match the layer to the responsibility below
and respect the dependency direction. Module: `github.com/rundock-dev/go-template`.

## The map

| You are writing… | It belongs in… | Notes |
|------------------|----------------|-------|
| Entry point / process wiring | `cmd/api` | Thin `main()`; bootstrap ladder in `run()`. |
| A new HTTP handler / route | `internal/http` | Parse, delegate to a service, respond. Register in `router.go`. No business logic, no DB. |
| HTTP middleware | `internal/http/middleware` | e.g. `RequestLogger`, `Metrics`. |
| Business logic / validation | `internal/service` | The only place rules live. Declares the repository interfaces it needs. |
| SQL / persistence | `internal/repository` | Hand-written SQL over the pgx pool. Maps not-found → `apperr.KindNotFound`. No business logic. |
| Domain entity / value type | `internal/domain` | Pure types. **Imports nothing internal.** |
| Typed errors | `internal/apperr` | `Error{Kind,Message,Op,Err}`; `Kind` → HTTP status; user-safe messages. |
| Config / env reading | `internal/config` | Single source of truth. **Only** package that reads the environment. |
| Structured logging setup | `internal/logger` | `slog` JSON (prod) / text (dev). Passed down, never global. |
| Metrics | `internal/metrics` | Own Prometheus registry. |
| Database pool | `internal/database` | pgx pool. No ORM. |
| Redis client | `internal/redis` | go-redis. |
| Background job / worker | `internal/worker` | Implement the `Worker` interface; register with the `Manager`. `Heartbeat` is the example. |
| Reusable, import-safe helper | `pkg/*` (e.g. `pkg/respond`) | Stdlib-only where possible. **Imports nothing internal.** |
| DB schema change | `migrations/` | Add via `make migrate-create`. |
| Unit test | Next to the code (`*_test.go`) | Especially services, using fakes for interfaces. |
| Integration test | `test/integration` | Behind `//go:build integration`. For DB-touching code. |

## Dependency direction (state it explicitly)

Dependencies point **one way only**:

```
cmd → internal/http → internal/service → internal/repository → internal/database
```

- `internal/domain` is imported by `service` and `repository` but **imports nothing
  internal**.
- `pkg/*` **imports nothing internal** — keep it safe to import from anywhere.
- A handler never calls the database; it calls a service.
- A service never imports a concrete repository; it depends on an interface it declares.
- A repository never contains business logic.
- Never create a circular dependency between packages.

## Quick placement test

Ask: *"What is this code's single responsibility?"*

- Turns an HTTP request into a call and a response → `internal/http`.
- Decides *what should happen* (rules, validation, orchestration) → `internal/service`.
- Reads or writes rows → `internal/repository`.
- Describes *what a thing is* → `internal/domain`.
- Useful outside this app with no internal deps → `pkg/*`.

If a piece of code seems to fit two layers, it is doing two jobs — split it.
