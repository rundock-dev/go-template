# AI_REVIEW.md — Pre-completion review checklist

Run this checklist before declaring any change complete. Tick every box or fix the gap.
Do not report work as done while a box is unchecked.

## Architecture & layering

- [ ] Dependency direction holds: `cmd → http → service → repository → database`.
- [ ] `internal/domain` imports no internal package.
- [ ] `pkg/*` imports no internal package (stays import-safe).
- [ ] No business logic in handlers; handlers only parse, delegate, and respond.
- [ ] No database access from the HTTP layer.
- [ ] No business logic in repositories; data access only.
- [ ] Interfaces are declared in the consumer package (service owns its repo interface).
- [ ] No forbidden pattern introduced (DI framework, ORM, global state/logger,
      `init()` side effects, panic control flow, reflection DI, circular deps,
      env reads outside `internal/config`).

## Readability

- [ ] Packages and functions are small and single-purpose.
- [ ] Names are clear; exported symbols have doc comments.
- [ ] No dead code, commented-out blocks, or speculative abstractions.

## Tests present & passing

- [ ] New/changed services have unit tests (with fakes for their interfaces).
- [ ] DB-touching code has a `//go:build integration` test under `test/integration`.
- [ ] `make test` passes; `make test-integration` passes where relevant.

## Docs updated

- [ ] `docs/` and the relevant `AI_*.md` / `CLAUDE.md` reflect any new module, config,
      endpoint, or convention.
- [ ] New config keys are documented and grouped under the right prefix.

## Error handling & wrapping

- [ ] Every returned error is wrapped with context via `fmt.Errorf("op: %w", err)`.
- [ ] Boundary errors are typed `apperr` with a `Kind` and a user-safe `Message`.
- [ ] Not-found is mapped to `apperr.KindNotFound` in the repository.
- [ ] No internal detail leaks to clients; only user-safe messages are exposed.

## Structured logging

- [ ] Logging uses the injected `slog.Logger` (no global logger, no `fmt.Println`).
- [ ] Log entries use structured key/value pairs, not interpolated strings.
- [ ] Log levels are appropriate; no secrets or PII are logged.

## Performance

- [ ] `context.Context` is propagated to all I/O and honoured for cancellation.
- [ ] No N+1 queries; SQL is scoped and indexed where needed.
- [ ] No unbounded goroutines, leaks, or blocking calls on the hot path.

## Security

- [ ] All SQL uses parameterised queries (no string concatenation of inputs).
- [ ] Input is validated in the service layer before use.
- [ ] No secrets in code, logs, or errors; config supplies them.

## API consistency

- [ ] Routes follow the existing `/api/v1/...` shape and are registered in `router.go`.
- [ ] Responses use the shared `pkg/respond` helper; status codes derive from `apperr`.
- [ ] Request/response shapes and error bodies match existing handlers.

## Final gate

- [ ] `make fmt`, `make vet`, `make lint`, and `make test` all pass.
