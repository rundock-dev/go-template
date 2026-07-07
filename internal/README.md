# internal — private application packages

**Purpose.** The application's own packages. Under Go's rules, everything below
`internal/` is importable only within this module (`github.com/rundock-dev/go-template`)
— it is not part of the public API and cannot be imported by other projects.

**Owner.** The whole team. Each package has one responsibility; keep packages and
functions small.

**Allowed content.** The layers of the service, each in its own package:

| Package | Responsibility |
|---------|----------------|
| `config` | Typed env; the **only** reader of the environment |
| `logger` | `slog` setup (JSON prod / text dev); passed down, never global |
| `apperr` | Typed `Error{Kind,Message,Op,Err}`; `Kind` → HTTP status; user-safe messages |
| `metrics` | Own Prometheus registry |
| `database` | pgx pool, no ORM |
| `redis` | go-redis client |
| `domain` | Core entities; **imports nothing internal** |
| `repository` | Hand-written SQL over pgx; maps not-found → `apperr.KindNotFound` |
| `service` | Business logic; declares its own repository interfaces |
| `worker` | `Worker` interface + `Manager` + `Heartbeat` example |
| `http` | chi router/server/health/handlers (`package http`, imported as `httpsrv`) |
| `http/middleware` | `RequestLogger`, `Metrics` |

**The dependency rule.** Dependencies point one direction only:

```
cmd → internal/http → internal/service → internal/repository → internal/database
```

- `internal/domain` is imported by `service` and `repository` but **imports nothing
  internal**.
- A handler calls a service, never the database.
- A service depends on a repository *interface it declares itself*, never a
  concrete repository.
- A repository holds SQL, never business logic.

**Forbidden content.**
- **Circular dependencies** between packages.
- **Business logic in handlers** (`internal/http`) — it belongs in `internal/service`.
- **Database access from the HTTP layer** — handlers go through services.
- Reading the environment outside `internal/config`.
- Global mutable state, `init()` side effects, a global logger, or any DI
  framework.

**Specifics.** See **AI_PROJECT_STRUCTURE.md** for where each kind of code belongs,
the top-level **CLAUDE.md** for the architecture table, and
[`examples/`](../examples/) for per-layer skeletons.
