# tools/

Developer CLI tools this project uses. `make tools` installs the canonical set;
the pinned `go install` lines below are the individual sources of truth. Bump the
versions here (and in the Makefile) together, and keep them consistent with what
CI uses.

> The versions below are known-good pins for the Go 1.26 toolchain. Adjust to the
> latest release when you upgrade; the `@version` is a pin, not a hard floor.

## Required

| Tool | Purpose | Install |
|------|---------|---------|
| **golangci-lint** | Aggregated Go linters (`make lint`). | `go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.1.6` |
| **sqlc** | Optional type-safe SQL codegen (see [`sqlc.yaml`](../sqlc.yaml); `make sqlc`). | `go install github.com/sqlc-dev/sqlc/cmd/sqlc@v1.28.0` |
| **golang-migrate** (`migrate`) | Database migrations over `./migrations` (`make migrate-*`, [`scripts/migrate.sh`](../scripts/migrate.sh)). | `go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@v4.18.2` |
| **govulncheck** | Vulnerability scanning against the Go vuln database (CI). | `go install golang.org/x/vuln/cmd/govulncheck@v1.1.4` |
| **goreleaser** | Cross-platform release builds (see [`.goreleaser.yaml`](../.goreleaser.yaml); release CI). | `go install github.com/goreleaser/goreleaser/v2@v2.7.0` |

## Optional

| Tool | Purpose | Install |
|------|---------|---------|
| **go-task** (`task`) | Task runner, an alternative to Make for those who prefer it. | `go install github.com/go-task/task/v3/cmd/task@v3.42.1` |

## Notes

- Installed binaries land in `$(go env GOBIN)` (or `$(go env GOPATH)/bin`). Make
  sure that directory is on your `PATH`.
- `migrate` **must** be built with the `postgres` build tag (as above) or it
  cannot talk to PostgreSQL.
- CI installs `govulncheck` at `@latest` and runs `golangci-lint` via its GitHub
  Action; the pins here are for reproducible local installs.
- Prefer running everything through the Make targets (`make lint`, `make sqlc`,
  `make migrate-up`, …) rather than invoking the tools directly.
