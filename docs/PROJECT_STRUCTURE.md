# Project structure

The module is `github.com/rundock-dev/go-template`. The layout follows the common
Go convention: `cmd/` for entry points, `internal/` for private application code,
`pkg/` for import-safe libraries, and supporting directories for config, deploy,
scripts, tests, and tooling.

```
go-template/
├── cmd/
│   └── api/              # main package, command "api" — the bootstrap ladder
│       └── main.go
├── internal/             # private application code (not importable externally)
│   ├── config/           # typed env config; single source of truth; Load()
│   ├── logger/           # slog setup (JSON in prod, text in dev)
│   ├── apperr/           # centralised typed errors; Kind → HTTP status
│   ├── metrics/          # owns a Prometheus registry + HTTP metrics
│   ├── database/         # pgxpool; pings on startup; no ORM
│   ├── redis/            # go-redis client; pings on startup
│   ├── domain/           # core entities (User); imports no other internal pkg
│   ├── repository/       # hand-written SQL over pgx; one type per aggregate
│   ├── service/          # business logic; declares its own repo interfaces
│   ├── worker/           # Worker interface + Manager + example Heartbeat
│   └── http/             # chi router, Server, health, handlers (import as httpsrv)
│       └── middleware/   # custom RequestLogger + Metrics middleware
├── pkg/
│   └── respond/          # stdlib-only JSON writer; import-safe; no internal deps
├── configs/              # example config / .env templates
├── deploy/               # deployment manifests (Docker Compose, k8s, etc.)
├── scripts/              # helper scripts invoked by Make/Task targets
├── docs/                 # these guides
├── examples/             # runnable usage examples
├── test/
│   └── integration/      # //go:build integration tests (testcontainers)
├── tools/                # pinned dev tools (tools.go pattern)
├── migrations/           # golang-migrate SQL: NNNN_name.up.sql / .down.sql
└── .github/              # CI workflows, Dependabot, CodeQL, issue templates
```

## Top-level directories

| Directory | Purpose |
|-----------|---------|
| `cmd/` | Executable entry points. Each subdirectory is one `main` package. `cmd/api` is the HTTP service (command `api`) and holds only the bootstrap. |
| `internal/` | Private application code. The Go toolchain forbids importing it from outside this module, which keeps the public surface small. |
| `pkg/` | Libraries safe for anyone to import: stdlib-only, no dependency on `internal/`. `pkg/respond` is the shipped example. |
| `configs/` | Example configuration and `.env` templates. Real secrets never live here. |
| `deploy/` | Deployment manifests (Compose files, Kubernetes YAML, etc.). See [DEPLOYMENT.md](DEPLOYMENT.md). |
| `scripts/` | Shell/helper scripts, typically wrapped by Make/Task targets. |
| `docs/` | Documentation (this directory). |
| `examples/` | Small, runnable examples showing how to use pieces of the template. |
| `test/` | Cross-cutting tests that do not belong to one package — chiefly `test/integration`, guarded by the `integration` build tag. |
| `tools/` | Pinned versions of developer tooling (golang-migrate, sqlc, linters) via the `tools.go` pattern, so everyone runs the same versions. |
| `.github/` | CI workflows, Dependabot config, CodeQL, and issue/PR templates. |
| `migrations/` | golang-migrate SQL files, `NNNN_name.up.sql` / `.down.sql`. |

## Where new code belongs

| You are adding… | Put it in… |
|-----------------|-----------|
| A new HTTP endpoint | A handler in `internal/http` (register it on the router); no logic here. |
| Business rules / validation | A service in `internal/service`, with its own repository interface. |
| A new database query | A method on a repository in `internal/repository` (hand-written SQL). |
| A core entity or value type | `internal/domain` (no imports of other internal packages). |
| A background job | A `Worker` in `internal/worker`, added to the `Manager` in `cmd/api`. |
| Custom middleware | `internal/http/middleware` (only if it needs application types; else use chi's). |
| A new owned resource (queue, cache, client) | Its own `internal/<name>` package with a `New(ctx, cfg)` constructor that pings/verifies. |
| A generic, dependency-free helper | `pkg/` — only if it has no `internal/` imports. |
| A new configuration value | A typed field in `internal/config` with `env`/`envDefault`/`validate` tags. |
| A schema change | A new pair of files in `migrations/`. |
| A new binary | A new subdirectory under `cmd/`. |

If a new package would need to import something "above" it (e.g. domain importing
http), the design is inverted — see the dependency rules in
[ARCHITECTURE.md](ARCHITECTURE.md).
