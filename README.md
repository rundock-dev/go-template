# go-template — Go Engineering Standard

A **GitHub Template Repository** that encodes one opinionated, explicit way to build
Go services — from small internal tools to large SaaS backends. It is not a demo
and not a boilerplate to copy by hand: click **Use this template**, run one setup
command, and start building on an architecture that is already documented,
tested, and CI-ready.

The template optimises for **explicit architecture, readability, testing,
documentation, and AI-assisted development**. Every dependency is visible, every
directory explains itself, and there is no hidden runtime magic.

---

## Core principles

- **Explicit over magic** — dependencies are constructed in `main()` and passed
  down. No DI framework (no Wire/Dig/FX), no service locator, no global state, no
  `init()` side effects.
- **Simplicity** — understandable after one read, by a junior developer or an AI agent.
- **Documentation driven** — every architectural decision is written down.
- **AI first** — `CLAUDE.md`, `AGENTS.md`, and the `AI_*.md` files let agents
  navigate and extend the project without tribal knowledge.

---

## Quick start

```bash
# 1. Create your repo from this template on GitHub ("Use this template"), then clone it.
git clone https://github.com/<you>/<your-service>.git && cd <your-service>

# 2. Rename the module to your own path (one setup command).
./scripts/init.sh github.com/<you>/<your-service>

# 3. Install tooling and prepare local config.
make setup        # installs tools, copies .env.example → .env, downloads modules

# 4. Bring up Postgres + Redis + the app.
make docker-up    # or: make migrate-up && make run  (with your own Postgres/Redis)

# 5. Verify.
curl localhost:8080/livez
curl localhost:8080/readyz
```

Requires **Go 1.26+** and **Docker** (for the local stack and integration tests).

---

## The bootstrap ladder

Startup is a single, explicit, ordered sequence in
[`cmd/api/main.go`](cmd/api/main.go). `main()` is thin and delegates to `run()`:

```
Config → Logger → Metrics → Database → Redis → Repositories → Services → HTTP → Workers → Graceful shutdown
```

Each stage constructs a component and hands it to the next. Shutdown is driven by
`SIGINT`/`SIGTERM`: the HTTP server drains in-flight requests and workers stop on
context cancellation, all within a configurable timeout.

---

## Project layout

```text
cmd/            Application entry points — one binary per subdirectory (thin main → run)
internal/       Private application code (not importable outside this module)
  config/       Typed configuration; the only reader of the environment
  logger/       slog logger (JSON in prod, text in dev)
  apperr/       Centralized typed errors; Kind → HTTP status; user-safe messages
  metrics/      Private Prometheus registry + HTTP metrics
  database/     pgx connection pool (no ORM)
  redis/        go-redis client
  domain/       Core entities (imports nothing internal)
  repository/   Persistence: hand-written SQL over pgx
  service/      Business logic; declares its own repository interfaces
  worker/       Background worker interface, manager, and example
  http/         Transport: chi router, server, health, handlers
    middleware/ Custom request-logging and metrics middleware
pkg/            Genuinely reusable, import-safe packages (never import internal/*)
  respond/      stdlib-only JSON response helper
configs/        Environment configuration examples
deploy/         Kubernetes manifests and deployment notes
migrations/     golang-migrate SQL migrations
scripts/        init / setup / migrate helper scripts
docs/           Architecture, guides, ADRs, prompt library, upgrade notes
examples/       Copy-paste skeletons that mirror the real implementations
test/           Docker-based integration tests (build tag: integration)
tools/          Required CLI tooling and pinned versions
.github/        Issue/PR templates, CODEOWNERS, Dependabot, CodeQL, CI, release
```

Every directory contains a `README.md` describing its purpose, owner, and what
does and does not belong there.

---

## Architecture at a glance

Dependencies point in one direction:

```
cmd → internal/http → internal/service → internal/repository → internal/database
                                   ↘ internal/domain ↙
```

- `internal/domain` imports no other internal package.
- `pkg/*` is import-safe and imports no `internal/*`.
- Handlers translate HTTP ↔ services and contain **no** business logic.
- The HTTP layer never touches the database directly.
- Repositories contain **no** business logic — only data access.

See [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md) for the full picture.

---

## HTTP surface

| Method | Path                 | Purpose                                   |
| ------ | -------------------- | ----------------------------------------- |
| GET    | `/livez`, `/healthz` | Liveness (no dependency checks)           |
| GET    | `/readyz`            | Readiness (checks Postgres + Redis)       |
| GET    | `/metrics`           | Prometheus metrics                        |
| GET    | `/api/v1/users/{id}` | Example read handler                      |
| POST   | `/api/v1/users`      | Example write handler (`{email, name}`)   |

Errors return `{"error":{"message":"..."}}` with a status mapped from the
error's `Kind`.

---

## Configuration

All configuration comes from environment variables (optionally seeded from a
`.env` file), read **once** by `internal/config` and validated at startup.
Variables are grouped by prefix: `HTTP_`, `LOG_`, `DB_`, `REDIS_`, `METRICS_`,
plus `APP_ENV`. Copy `.env.example` to `.env` to get started. Full reference:
[`docs/CONFIGURATION.md`](docs/CONFIGURATION.md).

---

## Common commands

```bash
make build             # build ./cmd/api → bin/api
make run               # run the service
make test              # unit tests (go test -race ./...)
make test-integration  # Docker-based integration tests (needs Docker)
make lint              # golangci-lint
make cover             # coverage report
make migrate-up        # apply database migrations
make docker-up         # app + postgres + redis
make init              # rename the module (scripts/init.sh)
```

`Taskfile.yml` mirrors these as `task <name>` for [go-task](https://taskfile.dev) users.

---

## Testing

- **Unit tests** live beside the code they test and run with `make test` — no
  Docker, no network. Services are tested against fake repositories.
- **Integration tests** live in `test/integration`, are guarded by the
  `//go:build integration` tag, and spin up real Postgres via
  [testcontainers-go](https://golang.testcontainers.org). Run `make test-integration`.

More in [`docs/TESTING.md`](docs/TESTING.md).

---

## Documentation

| Guide | |
| --- | --- |
| [Architecture](docs/ARCHITECTURE.md) | Layers, dependency direction, request lifecycle |
| [Bootstrap](docs/BOOTSTRAP.md) | The startup ladder, stage by stage |
| [Configuration](docs/CONFIGURATION.md) | Every environment variable |
| [Project Structure](docs/PROJECT_STRUCTURE.md) | Where new code belongs |
| [Testing](docs/TESTING.md) | Unit, integration, coverage |
| [Logging](docs/LOGGING.md) | Structured logging with slog |
| [Security](docs/SECURITY.md) | Secrets, headers, dependencies |
| [Release](docs/RELEASE.md) | Versioning and release workflow |
| [Deployment](docs/DEPLOYMENT.md) | Docker, Kubernetes, probes |
| [Troubleshooting](docs/TROUBLESHOOTING.md) | Common problems and fixes |

**For AI agents:** start with [`CLAUDE.md`](CLAUDE.md) / [`AGENTS.md`](AGENTS.md),
the rules in [`AI_RULES.md`](AI_RULES.md), and the review checklist in
[`AI_REVIEW.md`](AI_REVIEW.md). Reusable prompts live in
[`docs/prompts/`](docs/prompts/) and decisions in [`docs/adr/`](docs/adr/).

---

## Forbidden patterns

This template deliberately rules out: Uber FX, Dig, Wire, any ORM, global mutable
state, panic-based control flow, reflection-based dependency injection, magic
package initialisation, circular dependencies, business logic inside handlers,
and database access inside the HTTP layer. See
[`AI_RULES.md`](AI_RULES.md) and [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md).

---

## License

Add your license here (e.g. a `LICENSE` file). This template ships without one so
you can choose.
