# AI_RULES.md — Hard rules

Imperatives for any agent changing this repository. When a request conflicts with a
DON'T, refuse and explain why. These rules are not negotiable.

## DO

- **Wrap every returned error with context:** `fmt.Errorf("op: %w", err)`. Preserve the
  chain with `%w`; never discard the cause.
- **Use typed errors at boundaries.** Construct `apperr.New`/`apperr.Wrap` with a `Kind`
  and a **user-safe** `Message`. Let `apperr` map `Kind` → HTTP status.
- **Pass `context.Context` as the first argument** to anything doing I/O, and propagate
  it down. Never store a context in a struct.
- **Read configuration only through `internal/config`.** It is the single source of
  truth, loaded once at startup into a typed struct.
- **Declare interfaces in the consumer package.** A service defines the repository
  interface it needs; the repository just satisfies it.
- **Keep the dependency direction:** `cmd → http → service → repository → database`.
  `domain` imports nothing internal; `pkg/*` imports nothing internal.
- **Put business logic in `internal/service` only.** Validate and enforce rules there.
- **Write hand-written SQL in `internal/repository`** over the pgx pool; map not-found
  to `apperr.KindNotFound`.
- **Log with `slog`** using structured key/value pairs; pass the injected logger down.
- **Construct dependencies explicitly** in `cmd/api/main.go` following the bootstrap
  ladder, and pass them in.
- **Keep `main()` thin.** All wiring lives in `run()`, which returns an error.
- **Make shutdown graceful.** Respect context cancellation; drain workers and the HTTP
  server on SIGINT/SIGTERM.
- **Add tests with the feature.** Unit-test services; add `//go:build integration`
  tests under `test/integration` for DB-touching code.
- **Keep packages and functions small** and single-purpose.
- **Run `make fmt`, `make vet`, `make lint`, and `make test`** before declaring done.

## DON'T

- **Never introduce a DI framework** — no Uber FX, Dig, or Wire, and no reflection-based
  or service-locator DI.
- **Never add an ORM.** SQL is hand-written over pgx.
- **Never read `os.Getenv` (or any env access) outside `internal/config`.**
- **Never introduce global mutable state** or a global logger.
- **Never use `init()` for side effects** or hidden wiring.
- **Never use panic for control flow.** Return errors.
- **Never put business logic in handlers** (`internal/http`).
- **Never access the database from the HTTP layer.** Go through a service.
- **Never put business logic in repositories** — data access only.
- **Never let `internal/domain` import another internal package.**
- **Never let `pkg/*` import an internal package.**
- **Never create circular dependencies** between packages.
- **Never swallow an error** or return it unwrapped where context matters.
- **Never leak internal detail to clients** — expose only `apperr` user-safe messages.

## Forbidden patterns (full list — refuse to introduce)

Uber FX · Dig · Wire · any ORM · global mutable state · panic-based control flow ·
reflection-based DI · magic package `init()` · circular dependencies · business logic
in handlers · DB access in the HTTP layer · reading env outside the config package ·
a global logger.
