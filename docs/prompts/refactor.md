# Prompt: safe refactor

Copy the block below and fill in the placeholders. A refactor changes structure,
never behaviour — the tests are your contract.

---

You are refactoring code in the Go service `github.com/rundock-dev/go-template`.
The goal is to improve the structure without changing observable behaviour. Read
`docs/ARCHITECTURE.md` first so the result still honours the layering.

## Scope

- **Target:** `<file(s), package, or type to refactor>`
- **Goal:** `<what should be better afterwards — readability, cohesion, removing duplication, etc.>`
- **Explicitly out of scope:** `<anything you must NOT touch>`

## Rules

1. **Preserve behaviour.** No change to public APIs, HTTP responses, error kinds,
   log output, or SQL semantics unless I explicitly ask for it. If a behaviour
   change seems necessary, stop and ask.
2. **Keep tests green the whole way.** Run `go test ./...` (and
   `go test -tags=integration ./test/...` if you touch the repository/database)
   before you start, so you have a baseline, and after every meaningful step.
   Never modify a test to make a refactor "pass" unless the test was asserting an
   implementation detail — and call that out if so.
3. **Respect the layering.** The dependency direction stays
   `cmd → http → service → repository → database`; `domain` imports nothing
   internal; services depend on their own consumer-defined interfaces; the env is
   read only in `internal/config`. A refactor must not create a new
   layering violation.
4. **No scope creep.** Do not add features, rename things beyond what the goal
   requires, or "tidy" unrelated files. If you notice other improvements, list
   them for later instead of doing them now.
5. **Small, reversible steps.** Prefer a sequence of small commits, each of which
   keeps the build and tests green, over one large rewrite.

## Forbidden — a refactor must never introduce these

- A DI framework (Wire/Dig/FX), a service locator, or reflection-based wiring.
- An ORM in place of hand-written `pgx` SQL.
- Package-level mutable globals or `init()` side effects.
- `panic` as control flow.
- Business logic moving into handlers, or database access into the HTTP layer.

## Definition of done

- [ ] Behaviour is identical: same responses, same error kinds, same log fields.
- [ ] `go test ./...` (and integration tests, if relevant) pass, unchanged in
      intent from the baseline.
- [ ] `go vet ./...` and `gofmt` are clean.
- [ ] The diff is limited to the stated scope.
- [ ] A short note of what changed and why, plus any follow-ups you deferred.

Before editing, show me your plan: what you will restructure, the steps, and how
you will confirm behaviour is unchanged.
