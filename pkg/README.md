# pkg — reusable, import-safe packages

**Purpose.** Genuinely generic helpers that could be lifted into another project
unchanged. Unlike `internal/*`, packages here are importable from anywhere. Today
that is [`pkg/respond`](respond/respond.go), a stdlib-only JSON response helper.

**Owner.** Whoever adds a package here owns keeping it dependency-free and stable —
other code (and potentially other projects) depends on it.

**Allowed content.**
- Small, single-purpose utilities with no knowledge of this application's domain,
  transport, or error types.
- Standard-library dependencies wherever possible.

**Forbidden content.**
- **Importing `internal/*`** — anything under `pkg/` must stay import-safe. If a
  helper needs an application type (a domain entity, `apperr`, the config), it is
  not generic and belongs in `internal/*` instead.
- Global mutable state or `init()` side effects.

**The bar for adding something here.** Ask: *"Could this package be copied into an
unrelated Go service and still make sense, with no edits?"* If yes — no internal
imports, no domain knowledge — it may live in `pkg/`. If you are unsure, put it in
`internal/*`; promoting it later is cheap, and a leaky `pkg/` package is not.

**Specifics.** [`pkg/respond`](respond/respond.go) is the reference: it depends only
on `encoding/json` and `net/http` and knows nothing about users, errors, or config.
See **AI_PROJECT_STRUCTURE.md** for the placement test.
