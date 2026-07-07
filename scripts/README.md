# scripts/

Helper scripts for setting up and maintaining the project. Each is POSIX/bash and
begins with `set -euo pipefail`. Make them executable once with
`chmod +x scripts/*.sh`, or invoke them via `bash scripts/<name>.sh`.

| Script | What it does | Run it |
|--------|--------------|--------|
| [`init.sh`](init.sh) | Renames the template module path (`github.com/rundock-dev/go-template`) to your new module across `go.mod` and all `.go`/`.md`/`.yml`/`.yaml` files. Backs nothing out — commit first. | `./scripts/init.sh github.com/acme/orders` |
| [`setup.sh`](setup.sh) | First-time setup: creates `.env` from `.env.example` (if absent), runs `go mod download`, and installs tooling via `make tools`. | `./scripts/setup.sh` |
| [`migrate.sh`](migrate.sh) | Thin wrapper around the `migrate` CLI over `./migrations`, using `DB_DSN` (defaults to the local dev DSN). Subcommands: `up`, `down [N]`, `create <name>`, `version`. | `./scripts/migrate.sh up` |

## Notes

- `init.sh` is what `make init` calls. Run it once, immediately after cloning the
  template, then follow the printed next steps (`go mod tidy`, `cp .env.example .env`).
- `migrate.sh` needs the `migrate` CLI on `PATH` — see [`tools/README.md`](../tools/README.md).
- Override the database for a one-off migration run with `DB_DSN`, e.g.
  `DB_DSN=postgres://user:pass@host:5432/db?sslmode=require ./scripts/migrate.sh up`.
