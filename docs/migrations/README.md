# Template upgrade guide

> **This directory is about upgrading the _template itself_ — not the database.**
>
> Database **schema** migrations (`golang-migrate` up/down SQL files) live in the
> top-level [`migrations/`](../../migrations) directory and are a completely
> separate system. If you are here to add a column or a table, you are in the
> wrong place — see [`docs/prompts/migration.md`](../prompts/migration.md).

## What this is

`github.com/rundock-dev/go-template` is a starter template. Downstream projects
are created by copying or forking it, then diverge as they add their own code.
When the template itself improves — a bug fix in the bootstrap ladder, a new
convention, a dependency bump, a structural change — those improvements don't
automatically flow into projects that already forked it.

This directory holds **upgrade notes** that describe, version to version, what
changed in the template and how a downstream project should adopt those changes
by hand.

## How versions are tracked

The template records its identity and version in a `template.json` file at the
repository root:

```json
{
  "name": "go-template",
  "version": "1.4.0",
  "repository": "github.com/rundock-dev/go-template"
}
```

- **`name`** identifies the template.
- **`version`** is the template's own [semver](https://semver.org/) version,
  bumped when a release is cut (see [`docs/prompts/release.md`](../prompts/release.md)).

A downstream project should record which template version it was generated from
(for example, keep the `template.json` it was created with, or note the version
in its own README). That pinned version is the starting point for upgrades.

## How upgrade notes are published

When the template releases a new version that requires downstream action, we add
an upgrade note here named for the version range it bridges:

```
docs/migrations/<from>-to-<to>.md
```

For example `docs/migrations/1.3.0-to-1.4.0.md`. Each note covers exactly one
version step, so a project several versions behind applies the notes in sequence:
`1.2.0 → 1.3.0 → 1.4.0`, one file at a time.

Releases that need no downstream changes (pure internal refactors, docs) don't
need a note — the absence of a file means "nothing to do to upgrade across this
version".

## How a downstream project applies an upgrade

1. **Find your current template version.** Read the `template.json` version your
   project was generated from (or last upgraded to).
2. **List the notes in between.** Read every `<from>-to-<to>.md` in this
   directory that sits between your version and the target version, in order.
3. **Apply each note in sequence.** Each note tells you what changed and how to
   adopt it in your (now diverged) codebase — file moves, renamed functions, new
   config keys, dependency updates, and any manual steps. Apply them one version
   step at a time so problems are easy to isolate.
4. **Run the checks.** After each step, run `go build ./...`, `go test ./...`,
   and the integration suite (`go test -tags=integration ./test/...`) to confirm
   your project still builds and passes.
5. **Bump your recorded version.** Update the template version your project
   tracks (e.g. its `template.json`) to the version you upgraded to.

Because downstream projects diverge from the template, these notes are
**guidance, not an automated patch** — adapt each change to your project's
current shape and review the result.

## Upgrade note format

Each `<from>-to-<to>.md` should follow this shape:

```markdown
# Upgrade 1.3.0 → 1.4.0

## Summary
One or two sentences on what changed and why it matters downstream.

## Breaking changes
- What breaks and what you must do about it.

## Steps
1. Concrete, ordered actions (file moves, renames, new config keys, dep bumps).
2. …

## Verification
- Commands to run and what a successful result looks like
  (e.g. `go test ./...` passes, the service starts).

## Notes
- Anything optional, or context worth knowing.
```

### Example entry

```markdown
# Upgrade 1.3.0 → 1.4.0

## Summary
The request logger moved from `internal/http` into a dedicated
`internal/http/middleware` package and gained a request-duration field.

## Breaking changes
- `http.RequestLogger` no longer exists; import the middleware package instead.

## Steps
1. Replace imports of the old logger with
   `appmw "github.com/rundock-dev/go-template/internal/http/middleware"`.
2. Update `router.go` to call `appmw.RequestLogger(deps.Log)`.
3. Add the new `HTTP_LOG_REQUEST_BODY` config key to your `.env` if you want the
   optional body logging (defaults to off).

## Verification
- `go build ./...` and `go test ./...` pass.
- A request produces a structured log line including `duration_ms`.

## Notes
- No database changes in this release.
```
