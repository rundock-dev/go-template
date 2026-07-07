# Prompt: review a change

Copy the block below and point the agent at the diff or branch. It reviews
against this template's architecture and quality bar, and reports findings by
severity — it does not silently rewrite the code.

---

You are reviewing a change to the Go service `github.com/rundock-dev/go-template`.
Read `docs/ARCHITECTURE.md` first. Review the diff below (or the branch
`<branch-name>`) against every dimension listed. For each finding, give the file
and line, the problem, why it matters, and a concrete fix. Group findings as
**Blocking**, **Should fix**, or **Nit**. If a dimension is clean, say so.

## Change under review

`<paste the diff, or name the branch / PR>`

## Dimensions

1. **Architecture & layering.** Dependency direction
   (`cmd → http → service → repository → database`) is respected. `domain`
   imports nothing internal. Services depend on consumer-defined interfaces, not
   concrete repositories. No DB access in the HTTP layer, no business logic in
   handlers, env read only in `internal/config`. None of the forbidden patterns
   (DI framework, ORM, globals, `init()` side effects, `panic` flow, reflection
   DI) have crept in.
2. **Readability.** Clear names, small focused functions, no needless cleverness.
   Exported identifiers have doc comments. Comments explain *why*, not *what*.
3. **Tests.** New behaviour is covered. Services are unit-tested with fakes;
   repository/SQL changes have an integration test (`-tags=integration`). Tests
   assert behaviour, not implementation. Failure paths and edge cases are
   exercised, not just the happy path.
4. **Docs.** If behaviour, config, or the public API changed, the relevant guide
   under `docs/` is updated. New env vars are documented. A significant
   architectural choice is captured as an ADR under `docs/adr/`.
5. **Errors.** All errors are typed `apperr` with the right `Kind`. Causes are
   wrapped with context (`fmt.Errorf("…: %w", err)`), not swallowed. Only the
   HTTP layer maps errors to status codes. No internal detail leaks in
   client-facing messages.
6. **Logging.** Structured `slog` with useful key/values. Correct levels. No
   secrets, tokens, passwords, or full PII logged. No noisy logging in hot paths.
7. **Performance.** No obvious N+1 queries. Queries are bounded and use indexes
   where it matters. Context deadlines are honoured. No needless allocations in
   hot paths. Nothing unbounded read into memory.
8. **Security.** Input validated at the boundary. SQL is parameterised (no string
   concatenation). Authorisation checks are present where needed. No secrets in
   code or logs. See `docs/prompts/security.md` for the deeper pass.
9. **API consistency.** Routes, request/response shapes, status codes, and error
   bodies match the existing `/api/v1` conventions and the `User` endpoints.

## Output

- A findings list grouped by severity, each with file:line, the issue, the
  impact, and a suggested fix.
- A short overall verdict: is this safe to merge, merge-with-fixes, or
  needs-rework?

Do not modify the code — this is a review. Only report.
