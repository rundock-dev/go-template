# Releasing

Releases are cut from trunk, versioned semantically, and produced by CI so every
published artefact is reproducible and gated by the same checks.

## Branch strategy

**Trunk-based development with short-lived branches.**

- `main` is always releasable.
- Branch off `main` for a change, keep it small, merge back quickly (hours to a
  day or two), delete the branch.
- No long-running release or feature branches — they drift from trunk and make
  integration painful.

## Conventional Commits

Commit messages follow [Conventional Commits](https://www.conventionalcommits.org):

```
<type>[optional scope]: <description>

[optional body]
[optional footer, e.g. BREAKING CHANGE: ...]
```

Common types: `feat`, `fix`, `docs`, `refactor`, `test`, `chore`, `ci`, `perf`.

The type drives the version bump and populates the changelog:

| Commit | Bump |
|--------|------|
| `fix:` | patch |
| `feat:` | minor |
| `feat!:` or a `BREAKING CHANGE:` footer | major |

## Semantic versioning

Versions are `MAJOR.MINOR.PATCH`:

- **MAJOR** — incompatible/breaking changes.
- **MINOR** — new, backwards-compatible functionality.
- **PATCH** — backwards-compatible bug fixes.

## Tagging

A release is a signed, annotated Git tag on a green `main` commit:

```bash
git tag -s -a v1.4.0 -m "v1.4.0"
git push origin v1.4.0
```

The `v` prefix (`vMAJOR.MINOR.PATCH`) is the tag convention the release workflow
listens for.

## The release workflow

Pushing a `v*` tag triggers the release workflow in `.github`, which:

1. Checks out the tagged commit.
2. Runs the full CI gate (see below).
3. Builds the `api` binary for the target platforms.
4. Generates a changelog from the Conventional Commits since the previous tag.
5. Publishes a GitHub Release with the binaries and changelog attached, and
   builds/pushes the container image (see [DEPLOYMENT.md](DEPLOYMENT.md)).

## How CI gates a release

The same checks that gate a pull request gate a release — a tag cannot ship
artefacts unless they pass. At minimum:

| Gate | Target |
|------|--------|
| Format | `make fmt` (verify no diff) |
| Vet | `make vet` |
| Lint | `make lint` |
| Unit tests | `make test` |
| Build | `make build` |
| Vulnerabilities | `govulncheck` |
| Static analysis | CodeQL |

Integration tests (`make test-integration`, Docker-backed) run where a Docker
daemon is available. If any gate fails, the release does not publish — fix trunk,
re-tag, and push again.
