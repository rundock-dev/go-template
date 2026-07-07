# Prompt: cut a release

Copy the block below and fill in the placeholders. Releases are versioned with
semver, driven by Conventional Commits, and gated on green CI.

---

You are cutting a release of the Go service `github.com/rundock-dev/go-template`.
Read `docs/RELEASE.md` first and follow the repository's existing conventions.

## Inputs

- **Proposed version:** `<vX.Y.Z, or "you decide from the commits">`
- **Range since last release:** `<previous tag, e.g. v1.2.0>..HEAD`

## Steps

1. **Choose the version (semver).** Inspect the commits since the last tag and
   pick the bump:
   - **MAJOR** — a breaking change (API, config, or behaviour a downstream relies
     on). Conventional Commit `feat!:` / `fix!:` or a `BREAKING CHANGE:` footer.
   - **MINOR** — a backwards-compatible feature (`feat:`).
   - **PATCH** — a backwards-compatible bug fix (`fix:`), or only
     `docs:`/`chore:`/`refactor:` changes.

   Justify the chosen bump from the commit history.
2. **Check Conventional Commits.** Confirm the commits in range follow the
   `type(scope): subject` convention so the changelog can be generated from them.
   Flag any that don't.
3. **Write the changelog.** Group the changes under **Added / Changed / Fixed /
   Security** for this version. Call out breaking changes prominently with an
   upgrade note. If a `CHANGELOG.md` exists, prepend the new section; otherwise
   create one (Keep a Changelog format).
4. **Verify the gate is green.** The release must pass the full CI gate:
   `gofmt` clean, `go vet ./...`, `go build ./...`, `go test ./...`, the
   integration suite (`go test -tags=integration ./test/...`), and
   `govulncheck ./...`. Do not tag on a red build.
5. **Tag.** Create an annotated tag `vX.Y.Z` on the release commit
   (`git tag -a vX.Y.Z -m "…"`) whose message references the changelog section.
   Follow whatever branching model `docs/RELEASE.md` specifies (e.g. tag on the
   default branch).
6. **Template version.** If this repository is consumed as a template, bump the
   `version` in `template.json` to match, and if the release changes anything
   downstream projects must react to, add an upgrade note under
   `docs/migrations/` (see `docs/migrations/README.md`).

## Guardrails

- Never re-tag or move an existing version tag; cut a new patch instead.
- Do not push tags or publish until I confirm the version and changelog.

## Report back with

- The chosen version and the reasoning.
- The drafted changelog section.
- The CI/gate status.
- The exact tag command you would run (do not push until I approve).
