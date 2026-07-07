# configs/

Per-environment configuration references for the service.

## The single-reader rule

Only `internal/config` reads the environment. Every other package receives typed
values (a `time.Duration`, an `int32`, a `[]string`) as function arguments or
struct fields — never a raw environment string it has to parse. This keeps every
setting discoverable in one place and configuration testable. See
[`docs/CONFIGURATION.md`](../docs/CONFIGURATION.md) for the full variable
reference and validation behaviour.

## Precedence

`config.Load()` resolves each variable from the first source that provides it:

1. **Real environment variable** — always wins.
2. **`.env` entry** — loaded by `godotenv` from the current working directory as a
   developer convenience. Its absence is not an error. It never overrides a value
   already present in the real environment.
3. **Built-in default** — the `envDefault` baked into `internal/config`.

So, highest to lowest: **real environment → `.env` → built-in default**.

## Files in this directory

| File | Purpose |
|------|---------|
| [`development.env`](development.env) | Developer-friendly values (text logs, debug level, localhost Postgres/Redis). |
| [`production.env.example`](production.env.example) | Production-oriented reference (JSON logs, info level, TLS-required DSN, secret placeholders). |

These files are **references**, not files the application loads automatically —
the service only ever reads `.env` (via `godotenv`) plus the real environment.
Use them like this:

- **Local development** — copy the repository-root [`.env.example`](../.env.example)
  to `.env` (`cp .env.example .env`), then adjust from `development.env` as needed.
- **Production** — do not ship any of these files. Split the keys instead:
  - non-secret keys (`APP_ENV`, `HTTP_*`, `LOG_*`, `METRICS_*`, and the non-secret
    `DB_*`/`REDIS_*` tuning) go into a ConfigMap or your platform's env config;
  - secret keys (`DB_DSN`, `REDIS_PASSWORD`) come from a secret manager.

  See [`deploy/`](../deploy/) for Kubernetes examples wired exactly this way.

## Adding a variable

Add the field (with its `env`/`envDefault`/`validate` tags) to `internal/config`,
document it in [`docs/CONFIGURATION.md`](../docs/CONFIGURATION.md), and add it to
[`.env.example`](../.env.example) and the relevant files here. Never read the
variable anywhere outside `internal/config`.
