# Configuration

All configuration is read **once, at startup**, into a typed struct by the
`internal/config` package. No other package reads the environment — `config` is
the single source of truth. Downstream code receives typed values (a `time.Duration`,
an `int32`, a `[]string`), never a raw string it has to parse.

## How `.env` and the environment combine

`config.Load()` does three things, in order:

1. `godotenv.Load()` reads an optional `.env` file into the process environment.
   Its absence is **not** an error — `.env` is a developer convenience. It never
   overrides variables already set in the real environment.
2. `env.Parse` populates the struct from environment variables, applying the
   `envDefault` for anything unset.
3. `validator` checks the result against the `validate` tags and returns an error
   if any constraint fails.

Precedence, highest first: **real environment variable → `.env` entry → built-in
default**. In production, set real environment variables and do not ship a `.env`
file (see [SECURITY.md](SECURITY.md)).

Durations are Go duration strings — `15s`, `60s`, `1h`, `500ms`.

## Reference

Variables are grouped by prefix. The struct field for each group carries the
`envPrefix`, so e.g. the HTTP port is `HTTP_PORT`.

### Top level

| Variable | Type | Default | Description |
|----------|------|---------|-------------|
| `APP_ENV` | string | `development` | Runtime environment. Must be one of `development`, `staging`, `production`. |

### `HTTP_` — HTTP server

| Variable | Type | Default | Description |
|----------|------|---------|-------------|
| `HTTP_HOST` | string | `0.0.0.0` | Interface to bind. |
| `HTTP_PORT` | int | `8080` | Listen port. Validated `1`–`65535`. |
| `HTTP_READ_TIMEOUT` | duration | `15s` | Maximum time to read a request. |
| `HTTP_WRITE_TIMEOUT` | duration | `15s` | Maximum time to write a response; also drives the request `Timeout` middleware. |
| `HTTP_IDLE_TIMEOUT` | duration | `60s` | Keep-alive idle timeout. |
| `HTTP_SHUTDOWN_TIMEOUT` | duration | `20s` | Grace period to drain in-flight requests on shutdown. |
| `HTTP_CORS_ALLOWED_ORIGINS` | []string | `*` | Comma-separated allowed origins. |

### `LOG_` — logging

| Variable | Type | Default | Description |
|----------|------|---------|-------------|
| `LOG_LEVEL` | string | `info` | Minimum level. One of `debug`, `info`, `warn`, `error`. |
| `LOG_FORMAT` | string | `json` | Output format. One of `json`, `text`. |

### `DB_` — PostgreSQL pool

| Variable | Type | Default | Description |
|----------|------|---------|-------------|
| `DB_DSN` | string | `postgres://postgres:postgres@localhost:5432/app?sslmode=disable` | Connection string. |
| `DB_MAX_CONNS` | int32 | `10` | Maximum pool connections. Validated `min=1`. |
| `DB_MIN_CONNS` | int32 | `2` | Minimum idle connections. Validated `min=0`. |
| `DB_MAX_CONN_LIFETIME` | duration | `1h` | Maximum lifetime of a pooled connection. |
| `DB_CONNECT_TIMEOUT` | duration | `5s` | Timeout for connecting and for the startup ping. |

### `REDIS_` — Redis client

| Variable | Type | Default | Description |
|----------|------|---------|-------------|
| `REDIS_ADDR` | string | `localhost:6379` | Host and port. |
| `REDIS_PASSWORD` | string | *(empty)* | Password; empty means no auth. |
| `REDIS_DB` | int | `0` | Database number. |

### `METRICS_` — Prometheus

| Variable | Type | Default | Description |
|----------|------|---------|-------------|
| `METRICS_ENABLED` | bool | `true` | When false, no registry is built and no metrics endpoint is mounted. |
| `METRICS_PATH` | string | `/metrics` | Path the metrics handler is served at. |

## Validation behaviour

Validation happens at startup and fails fast: an invalid value aborts `Load()`,
which aborts `run()`, and the process exits before any dependency is built. The
constraints are declared as struct tags:

- `APP_ENV` — `oneof=development staging production`
- `HTTP_PORT` — `min=1,max=65535`
- `LOG_LEVEL` — `oneof=debug info warn error`
- `LOG_FORMAT` — `oneof=json text`
- `DB_MAX_CONNS` — `min=1`; `DB_MIN_CONNS` — `min=0`

A validation failure surfaces as `validate config: ...` on stderr. See
[TROUBLESHOOTING.md](TROUBLESHOOTING.md) for reading these messages.

## The single-reader rule

Only `internal/config` touches `os.Getenv`, `.env`, or the `env` tags. Everywhere
else, take the typed value you need as a function argument or struct field. This
keeps configuration testable (build a `config.Config` literal in a test), makes
every setting discoverable in one file, and prevents scattered, undocumented
environment reads.
