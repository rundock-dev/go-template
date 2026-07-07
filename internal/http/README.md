# internal/http — the HTTP transport layer

**Purpose** · The HTTP transport: server lifecycle, chi router wiring, health/readiness/liveness endpoints, and handlers that translate between HTTP and services.
**Owner** · Platform team (placeholder).
**Allowed content** · The `Server` wrapper, `NewRouter`/`RouterDeps`, `HealthCheck` and the health handler, example handlers (e.g. `userHandler`), and error-to-response mapping (`writeError`).
**Forbidden content** · Business logic and **direct database access** — handlers only decode requests, call services, and encode responses.

The package is named `http`; import it with an alias such as `httpsrv` where it sits alongside `net/http`. `NewRouter` takes all dependencies explicitly via `RouterDeps` (no global state) and mounts middleware, health, metrics, and `/api/v1` routes; `NewServer` wraps `*http.Server` with `Start`/`Shutdown`. Handlers turn service errors into responses via `apperr` (`HTTPStatus` + `UserMessage`). In the chain `cmd → http → service`, this layer consumes services and never reaches the repository or database directly.
