# Prompt: implement a new feature

Copy the block below into your agent, fill in the placeholders, and let it work
through the layers in order. Keep the "Forbidden" and "Review checklist"
sections — they are the guardrails.

---

You are implementing a new feature in the Go service
`github.com/rundock-dev/go-template`. Read `docs/ARCHITECTURE.md` and
`docs/PROJECT_STRUCTURE.md` before writing any code so you follow the existing
layering exactly. Mirror the existing `User` slice (domain → repository →
service → handler) as your reference implementation.

## Feature

- **Name:** `<feature-name>`
- **What it does:** `<one-paragraph description of the behaviour and the API it exposes>`
- **Acceptance criteria:** `<bullet list of observable outcomes, including error cases>`

## Architecture you must respect

The dependency direction is strictly one way:

```
cmd/api → internal/http → internal/service → internal/repository → internal/database
```

- `internal/domain` imports nothing internal — it holds plain entities only.
- `internal/config` is the only reader of the environment.
- Errors flow up as typed `internal/apperr` values; the HTTP layer is the only
  place that turns them into responses.
- A service declares the repository interface it needs **in the service
  package** (consumer-defined contract), and depends on that interface — never
  on a concrete repository type.

## Build it layer by layer

Work in this order and stop to confirm each layer compiles before moving on:

1. **Migration** — if the feature needs schema, add a `golang-migrate` up/down
   pair in `migrations/` (`NNNNNN_<description>.up.sql` and `.down.sql`). See
   `docs/prompts/migration.md`. Keep changes forward-only friendly.
2. **Domain type** — add the entity to `internal/domain`. Struct fields with
   JSON tags, no logic, no imports of other internal packages.
3. **Repository** — add hand-written SQL over the `pgx` pool in
   `internal/repository`. Parameterise every query (`$1`, `$2`, …). Translate
   `pgx.ErrNoRows` into `apperr.New(apperr.KindNotFound, …)`; wrap other errors
   with `fmt.Errorf("repository.<Type>.<Method>: %w", err)`.
4. **Service** — declare the repository interface next to the service, add the
   service type, and put **all** business rules and input validation here.
   Return typed `apperr` values for invalid input (`KindInvalid`),
   conflicts (`KindConflict`), etc.
5. **Handler** — add a handler in `internal/http` that only decodes the request,
   calls the service, and writes the result. Translate errors through the
   existing `writeError`. Register routes under `/api/v1` in `router.go` (or via
   the handler's `register` method).
6. **Wiring** — construct the repository and service explicitly in
   `cmd/api/main.go`'s `run()` ladder, and pass the service into `RouterDeps`.
   No globals, no `init()`, no DI framework.
7. **Tests** — unit-test the service with a fake repository (`go test ./...`),
   and add an integration test under `test/integration` guarded by the
   `integration` build tag for the repository SQL
   (`go test -tags=integration ./test/...`).

## Forbidden — do not introduce any of these

- A DI/wiring framework (Wire, Dig, FX) or a service locator.
- An ORM — use hand-written SQL over `pgx`.
- Package-level mutable globals, or `init()` functions with side effects.
- `panic` as control flow.
- Reflection-based dependency injection.
- Business logic or validation in HTTP handlers.
- Database access from the HTTP layer.
- Reading the environment anywhere other than `internal/config`.

## Review checklist — confirm before you finish

- [ ] Dependency direction is respected; no layer reaches sideways or upward.
- [ ] `domain` still imports nothing internal.
- [ ] All errors are typed `apperr` with the correct `Kind`, and only the HTTP
      layer maps them to status codes.
- [ ] Every SQL query is parameterised; no string-built SQL.
- [ ] Config additions live only in `internal/config` with defaults + validation.
- [ ] Logging uses `slog` with structured key/values, no secrets logged.
- [ ] `go test ./...` passes; integration tests pass with `-tags=integration`.
- [ ] `go vet ./...` and `gofmt` are clean.
- [ ] Public types and exported functions have doc comments.
- [ ] Relevant docs under `docs/` are updated if behaviour or config changed.

Show me the plan and the list of files you will touch before you start editing.
