# Prompt: fix a bug

Copy the block below, fill in the placeholders, and drive the agent through a
reproduce-first, root-cause-driven fix. Do not let it patch the symptom.

---

You are fixing a bug in the Go service `github.com/rundock-dev/go-template`. Work
methodically: reproduce first, understand the root cause, then fix it once at the
shared choke point. Read `docs/ARCHITECTURE.md` so your fix respects the layering.

## The bug

- **Summary:** `<bug-summary>`
- **Observed behaviour:** `<what actually happens, with any error message / status code>`
- **Expected behaviour:** `<what should happen>`
- **How to trigger:** `<request, input, or steps if known>`

## Method — follow in order, do not skip ahead

1. **Reproduce first.** Write a **failing** test that demonstrates the bug before
   you change any production code. Prefer a unit test on the service with a fake
   repository; use an integration test (`-tags=integration`) only if the bug is
   in the SQL or database behaviour. Show me the failing output.
2. **Find the root cause.** Trace the problem to where it actually originates —
   not where it surfaces. Read the relevant layer(s) and identify the true
   cause. State it explicitly in one or two sentences before fixing.
3. **Check every caller.** Search the codebase for all call sites of the buggy
   function/type. Decide whether the bug affects them too. If the same mistake
   appears in several places, that usually means the real fix belongs at a
   shared choke point they all go through — fix it there, once.
4. **Fix at the choke point.** Make the smallest change that addresses the root
   cause. Do not add unrelated cleanup or new features. Keep error handling
   typed (`apperr`) and keep the fix in the correct layer (validation in the
   service, SQL in the repository, HTTP translation in the handler).
5. **Verify.** The new test must now pass. Run `go test ./...` and, if the fix
   touched SQL or the database, `go test -tags=integration ./test/...`. Confirm
   nothing else regressed. Run `go vet ./...` and `gofmt`.

## Guardrails

- No symptom-patching: if you find yourself special-casing one input, re-check
  the root cause.
- Do not weaken or delete existing tests to make them pass.
- Keep the diff focused; note any adjacent issues you spot separately rather
  than fixing them here.
- Respect the forbidden patterns (no DI framework, no ORM, no globals, no
  business logic in handlers, no DB in the HTTP layer, env only in `config`).

## Report back with

- The root cause, in plain language.
- The failing test you added and why it now passes.
- The list of callers you checked and whether they were affected.
- The final diff and the test output.
