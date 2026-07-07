# `.github/` — repository automation & templates

This directory holds the GitHub-specific configuration for the repository: the
CI/CD workflows, dependency automation, code ownership, and the issue/PR
templates contributors see. Everything here is a starting template — search for
`your-org` and the `dockrun-dev/go-template` placeholders and replace them to
match your organisation.

## Workflows (`workflows/`)

| Workflow | Trigger | What it does |
| --- | --- | --- |
| `ci.yml` | Push & PR to `main` | Runs three jobs: **lint** (`golangci-lint`), **build & test** (`go build`, `go vet`, then `go test -race -covermode=atomic` with a coverage profile on a Go `1.26` matrix), and **govulncheck** (vulnerability scan). Docker-based integration tests (`-tags=integration`) are deliberately left out to keep this pipeline fast. |
| `codeql.yml` | Push & PR to `main`, plus a weekly schedule | Runs GitHub's CodeQL static analysis for the `go` language and uploads results to the Security tab. |
| `release.yml` | Push of a `v*` tag | Runs [GoReleaser](https://goreleaser.com) to build cross-platform binaries and publish a GitHub Release. Needs `contents: write` and a full checkout (`fetch-depth: 0`). |

The GoReleaser build itself is configured by [`.goreleaser.yaml`](../.goreleaser.yaml)
at the repository root: it builds `./cmd/api` for linux and darwin on amd64 and
arm64, packages `tar.gz` archives with checksums, and generates the changelog
from git history. Try it locally without publishing:

```sh
goreleaser release --snapshot --clean
```

## Dependency updates (`dependabot.yml`)

Dependabot opens weekly pull requests for Go modules (`gomod`, at the repository
root) and for the GitHub Actions used by the workflows above. Minor and patch Go
updates are grouped into a single PR to cut down on noise, and all update PRs are
labelled `dependencies`.

## Code ownership (`CODEOWNERS`)

Maps file patterns to the users or teams whose review is requested automatically
when a matching file changes. It ships commented out — uncomment the catch-all
line and add more specific rules once you have real owners.

## Labels (`labels.yml`)

The source of truth for the repository's label set (type, priority, status, area,
plus `good first issue` and `dependencies`). It is not applied automatically — run
a label-syncer action (for example `crazy-max/ghaction-github-labeler` or
`micnncim/action-label-syncer`) to push these labels to GitHub.

## Templates

- **`PULL_REQUEST_TEMPLATE.md`** — pre-fills every pull request with a summary,
  type-of-change checklist, a verification checklist (tests, lint, layering, no
  forbidden patterns), and a place to link issues.
- **`ISSUE_TEMPLATE/bug_report.yml`** — a structured bug form (auto-labelled
  `type: bug`).
- **`ISSUE_TEMPLATE/feature_request.yml`** — a structured feature form
  (auto-labelled `type: feature`).
- **`ISSUE_TEMPLATE/config.yml`** — disables blank issues and adds contact links
  to the documentation and discussions.
