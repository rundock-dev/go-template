# Architecture

This template favours **explicit wiring over magic**. Dependencies are
constructed once at startup and passed down by hand. There is no dependency-injection
framework, no service locator, and no global mutable state.

## Layers and dependency direction

Dependencies point **inwards**. Outer layers know about inner layers; inner
layers never import outer ones.

```
cmd/api ──▶ internal/{http, worker, service, repository, ...} ──▶ internal/domain
                                                                      ▲
pkg/respond  (leaf: stdlib only, import-safe, no internal deps) ──────┘ (independent)
```

| Layer | Package(s) | Responsibility | May import |
|-------|-----------|----------------|------------|
| Entry point | `cmd/api` | Bootstrap, wiring, shutdown | any `internal/*`, `pkg/*` |
| Transport | `internal/http`, `internal/http/middleware` | HTTP ↔ service translation only | service, apperr, config, metrics, respond |
| Business logic | `internal/service` | Validation and rules | domain, apperr |
| Persistence | `internal/repository` | Hand-written SQL over pgx | domain, apperr, database |
| Core entities | `internal/domain` | Plain data types | **nothing internal** |
| Infrastructure | `internal/{config,logger,metrics,database,redis}` | Owned resources | config (others), stdlib |
| Leaf utility | `pkg/respond` | Generic JSON writer | **stdlib only** |

Key rules:

- `internal/domain` imports no other internal package — it is the innermost layer.
- `pkg/respond` is import-safe: stdlib only, no application types. That is why it
  lives under `pkg/` rather than `internal/`.
- The service defines its **own** repository interface (`service.UserRepository`),
  so it depends on behaviour it declares, not on a concrete repository. This keeps
  services unit-testable with fakes and keeps the arrow pointing inwards.

## Request lifecycle

A request flows in one direction and the response unwinds back out:

```
chi middleware ─▶ app middleware ─▶ handler ─▶ service ─▶ repository ─▶ Postgres
(RequestID,        (RequestLogger,   (HTTP     (rules,    (SQL over    
 Recoverer,         Metrics)          only)     validation) pgx)         
 Timeout,
 Compress, CORS)
```

- **Middleware** — framework middleware (`RequestID`, `Recoverer`, `Timeout`,
  `Compress`, CORS) comes from chi. Custom middleware (`RequestLogger`, `Metrics`)
  lives in `internal/http/middleware` because it needs application types.
- **Handler** (`internal/http`) — parses input, calls a service, writes the
  response. No business logic, no database access.
- **Service** (`internal/service`) — validates input and applies rules. Returns a
  typed `apperr.Error` on invalid input.
- **Repository** (`internal/repository`) — runs hand-written SQL over pgx and maps
  `pgx.ErrNoRows` to `apperr.KindNotFound`.

## Error model

Errors are values that carry their own HTTP meaning. See `internal/apperr`.

```go
type Error struct {
    Kind    Kind   // classification → HTTP status
    Message string // user-safe text, returned to clients
    Op      string // operation name, for logs only
    Err     error  // wrapped cause, for logs only
}
```

- `Kind` maps to a status code: `KindInvalid`→400, `KindUnauthorized`→401,
  `KindForbidden`→403, `KindNotFound`→404, `KindConflict`→409, `KindInternal`→500.
- Below the transport layer, code **wraps and returns** errors (`apperr.Wrap`,
  `fmt.Errorf("...: %w", err)`); it never writes HTTP responses.
- The transport layer has a single translation point, `writeError`, which uses
  `apperr.HTTPStatus(err)` for the code and `apperr.UserMessage(err)` for the body.
  Unclassified errors become a generic `internal server error` so internals never
  leak. `Op` and the wrapped cause stay in logs only.

The wire format is always:

```json
{ "error": { "message": "..." } }
```

## Why no DI framework

The bootstrap is a short, readable function (`cmd/api/main.go` `run()`) that
constructs each dependency and passes it to the next. A reader can follow
construction order top to bottom. A framework (Wire, Dig, Uber FX) would add
generated code or runtime reflection, hide ordering, and make failures indirect.
The cost of explicit wiring — a few dozen lines — is far smaller than the cost of
that indirection, so we pay it deliberately.

## Forbidden patterns

| Pattern | Why it is banned |
|---------|------------------|
| DI frameworks (Uber FX, Dig, Wire) | Hide construction order behind reflection or codegen; the explicit ladder replaces them. |
| Reflection-based DI / service locators | Turn compile-time wiring into runtime lookups that fail late. |
| Any ORM | We use hand-written SQL over pgx; an ORM hides query cost and behaviour. |
| Global mutable state / package-level singletons | Break testability and make ordering implicit. |
| Magic `init()` side effects | Run before `run()` and outside the explicit ladder; hard to trace. |
| Panic-based control flow | Errors are values; panics are for truly unrecoverable bugs only. |
| Business logic in handlers | Handlers translate HTTP only; rules belong in services. |
| Database access in the HTTP layer | The transport layer must not reach past services into storage. |
| Circular dependencies | The inward-only arrow forbids them; break cycles by moving shared types to `domain`. |

If a change needs one of these, the design is wrong — reshape it instead.
