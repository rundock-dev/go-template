# Troubleshooting

Common problems, what causes them, and how to fix them. Most startup failures are
loud by design — the bootstrap ladder fails fast rather than running half-configured.

## Quick reference

| Symptom | Likely cause | Fix |
|---------|--------------|-----|
| `fatal: load config: validate config: ...` on startup | A config value fails a `validate` tag (bad `APP_ENV`, `HTTP_PORT` out of range, unknown `LOG_LEVEL`/`LOG_FORMAT`). | Correct the offending environment variable to an allowed value; see [CONFIGURATION.md](CONFIGURATION.md). |
| `fatal: connect database: ping database: connection refused` | Postgres is not running or `DB_DSN` is wrong/unreachable. | Start Postgres (`make docker-up`), check host/port/credentials in `DB_DSN`. |
| `fatal: connect redis: ping redis: ...` | Redis is not running or `REDIS_ADDR`/`REDIS_PASSWORD` is wrong. | Start Redis (`make docker-up`), verify `REDIS_ADDR` and password. |
| `bind: address already in use` | Another process holds `HTTP_PORT` (default `8080`). | Stop the other process, or set a different `HTTP_PORT`. |
| `/readyz` returns **503** | A dependency check failed — database or Redis is down. | Read the JSON body: the `checks` map names the failing dependency and its error. |
| Integration tests fail immediately with a Docker/daemon error | Docker is not running, or you ran them without the build tag. | Start Docker and run `make test-integration` (which passes `-tags=integration`). |
| `relation "users" does not exist` / migration errors | Migrations are not applied or are out of sync with the code. | Run `make migrate-up`; if drift persists, reconcile migration files in `migrations/`. |
| Unit tests can't find Docker but you only ran `go test ./...` | Nothing — unit tests never need Docker. | If you *want* integration tests, use `make test-integration`; otherwise ignore. |

## Config validation errors

`config.Load()` validates at startup and aborts on failure, so the process never
starts misconfigured. The message names the failing field:

```
fatal: load config: validate config: Key: 'Config.HTTP.Port' Error:Field validation for 'Port' failed on the 'max' tag
```

Read the `Key:` to find the struct field, map it back to its environment variable
(e.g. `Config.HTTP.Port` → `HTTP_PORT`), and set a value that satisfies the tag.
The constraints are listed in [CONFIGURATION.md](CONFIGURATION.md).

## Database / Redis connection refused

`database.New` and `redis.New` **ping on startup**, so a bad address fails fast
with a wrapped error rather than surfacing later as a mysterious request failure.

1. Confirm the dependency is running: `make docker-up` starts app + Postgres + Redis.
2. Check the address/credentials: `DB_DSN`, `REDIS_ADDR`, `REDIS_PASSWORD`.
3. From inside a container, remember `localhost` refers to the container, not the
   host — use the service name (e.g. `postgres`, `redis`) or host address.

## Port already in use

`bind: address already in use` means something already listens on `HTTP_HOST:HTTP_PORT`.
Find and stop it, or change `HTTP_PORT`. A previous instance that did not shut down
cleanly is a common culprit.

## Migrations out of sync

Schema errors at runtime (missing table/column) usually mean migrations were not
applied or the code is ahead of the database:

- Apply pending migrations: `make migrate-up`.
- Roll back the last one: `make migrate-down`.
- Create a new pair: `make migrate-create` (writes `NNNN_name.up.sql` /
  `.down.sql` in `migrations/`).

Keep migrations and code in the same change so they never drift.

## Integration tests needing Docker

Integration tests are guarded by `//go:build integration` and use testcontainers
to start a real Postgres. They require a running Docker daemon:

- `go test ./...` (or `make test`) **skips** them entirely — this is intended and
  not a failure.
- `make test-integration` compiles and runs them with `-tags=integration`; if
  Docker is not running, container startup fails. Start Docker and retry. See
  [TESTING.md](TESTING.md).

## Readiness returning 503

`GET /readyz` runs every dependency check and returns 503 if any fails, with a
body like:

```json
{ "status": "not_ready", "checks": { "database": "ok", "redis": "unavailable: ..." } }
```

The `checks` map pinpoints the failing dependency and its error. `GET /livez` and
`GET /healthz` do **not** check dependencies, so they stay green while `/readyz`
is red — that is the point: a dependency blip pulls the instance from the load
balancer without triggering a restart. See [DEPLOYMENT.md](DEPLOYMENT.md).
