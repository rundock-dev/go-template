# Deployment

The service is a single static binary (`./cmd/api`, command `api`) packaged as a
container image. It depends on PostgreSQL and Redis at runtime and is configured
entirely through [environment variables](CONFIGURATION.md).

## Building the image

```bash
make docker-build
```

This builds the container image for the `api` binary. Tagged releases also build
and push the image as part of the release workflow (see [RELEASE.md](RELEASE.md)).

## Running the stack locally

```bash
make docker-up     # start app + postgres + redis
make docker-down   # stop and remove the stack
```

`make docker-up` brings up the full local stack — the application together with
PostgreSQL and Redis — so you can exercise the service end to end. `make docker-down`
tears it down. Apply database migrations against the running Postgres with
`make migrate-up` (see [TROUBLESHOOTING.md](TROUBLESHOOTING.md) if the schema is
out of sync).

## Required environment in production

Set these explicitly in production; do not rely on the development defaults, and
do not ship a `.env` file (see [SECURITY.md](SECURITY.md)).

| Variable | Production guidance |
|----------|---------------------|
| `APP_ENV` | `production` (switches JSON logging on by default and enables `IsProduction()` behaviour). |
| `DB_DSN` | Real PostgreSQL DSN with `sslmode=require` (or stricter). Injected from a secret store. |
| `REDIS_ADDR` / `REDIS_PASSWORD` | Real Redis address and password. |
| `HTTP_PORT` | Port the platform routes to (default `8080`). |
| `HTTP_CORS_ALLOWED_ORIGINS` | Explicit allow-list, **not** the `*` default. |
| `LOG_LEVEL` / `LOG_FORMAT` | `info` (or `warn`) and `json`. |
| `HTTP_SHUTDOWN_TIMEOUT` | Long enough to drain in-flight requests within the orchestrator's grace period. |

The full reference — every variable, type, and default — is in
[CONFIGURATION.md](CONFIGURATION.md).

## Health and readiness probes

Wire your orchestrator's probes to the built-in endpoints:

| Endpoint | Checks | Use for |
|----------|--------|---------|
| `GET /livez` | process only, no dependencies | **Liveness** probe — restart the container if it fails. |
| `GET /healthz` | process only (alias of `/livez`) | Liveness / simple uptime checks. |
| `GET /readyz` | database **and** Redis; returns **503** if any is down | **Readiness** probe — gate traffic until dependencies are up. |

The split matters: liveness must not depend on Postgres or Redis, or a brief
database blip would trigger pointless restarts. Readiness *does* check
dependencies, so a pod is pulled from the load balancer while a dependency is
unavailable but is not killed. `GET /metrics` (default path) exposes Prometheus
metrics for scraping.

Example Kubernetes probes:

```yaml
livenessProbe:
  httpGet: { path: /livez, port: 8080 }
readinessProbe:
  httpGet: { path: /readyz, port: 8080 }
```

## Deploy manifests

Deployment manifests live under `deploy/` (Docker Compose for the local stack,
plus any Kubernetes or platform-specific manifests). Keep them in sync with the
environment reference above, and source all secrets from your platform's secret
store rather than committing them.

## Graceful shutdown in orchestrators

On `SIGTERM` the service drains in-flight requests and stops workers within
`HTTP_SHUTDOWN_TIMEOUT` before exiting (see [BOOTSTRAP.md](BOOTSTRAP.md)). Make
sure the orchestrator's termination grace period is **longer** than
`HTTP_SHUTDOWN_TIMEOUT`, so the drain completes before the container is killed.
