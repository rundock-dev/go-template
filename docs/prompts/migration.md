# Prompt: write a database migration

Copy the block below and fill in the placeholders. This is about **database
schema** migrations (`golang-migrate`, in the top-level `migrations/` directory).
For upgrading the *template itself*, see `docs/migrations/README.md` instead — a
different, unrelated system.

---

You are writing a database schema migration for the Go service
`github.com/rundock-dev/go-template`, which uses `golang-migrate` with plain SQL
files in the top-level `migrations/` directory. Read `docs/ARCHITECTURE.md` for
the repository conventions first.

## The change

- **What schema change is needed:** `<add table / add column / add index / …>`
- **Why:** `<the feature or fix that needs it>`

## Rules

1. **Up/down pair.** Create two files in `migrations/` with the next zero-padded
   sequence number and a snake_case description:
   - `migrations/<NNNNNN>_<description>.up.sql`
   - `migrations/<NNNNNN>_<description>.down.sql`

   The `up` applies the change; the `down` reverses it exactly (drop what up
   created). Keep them symmetric so the migration is reversible in development.
2. **Forward-only in production.** We roll **forward** in production — never run
   `down` against prod data. Therefore the `up` must be safe to apply to a live
   database: prefer additive changes, add columns as nullable or with a default,
   create indexes `CONCURRENTLY` where appropriate, and avoid destructive or
   long-locking operations. If you must drop or rename, do it as a staged,
   backwards-compatible sequence across releases. The `down` file exists for
   local reset and CI, not for production rollback.
3. **One concern per migration.** Don't bundle unrelated schema changes.
4. **Match the existing style.** Explicit column types, `NOT NULL` where the
   domain requires it, sensible defaults, `created_at` / `updated_at
   timestamptz` conventions consistent with the `users` table.

## Then wire it through the code

A schema change is not done until the Go side matches:

1. **Domain** — update the entity in `internal/domain` (add/remove fields, JSON
   tags) to reflect the new shape.
2. **Repository** — update the hand-written SQL in `internal/repository`: the
   `SELECT` column lists, `INSERT`/`UPDATE` statements, and the `Scan` targets
   must include the new columns. This template uses hand-written SQL over `pgx`,
   not an ORM — update every affected query by hand and keep them parameterised.
   *(If your downstream project has adopted `sqlc`, update the `.sql` query files
   and run `sqlc generate` instead of hand-editing the generated code, then
   reconcile the repository against the regenerated types.)*
3. **Service / handler** — thread any new field through validation and the
   request/response shapes if it is client-facing.
4. **Tests** — add or update the integration test under `test/integration`
   (`-tags=integration`) so the new columns are exercised against a real
   Postgres via testcontainers.

## Verify

- Apply and roll back locally: `migrate -path migrations -database "$DB_DSN" up`
  then `down 1`, confirming both directions succeed on a clean database.
- `go test ./...` and `go test -tags=integration ./test/...` pass.

## Report back with

- The two migration files.
- The list of Go files updated to match the schema.
- Confirmation that up and down both run cleanly.
