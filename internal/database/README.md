# internal/database — the PostgreSQL connection pool (pgx)

**Purpose** · Create and verify the `*pgxpool.Pool` used for all database access.
**Owner** · Platform team (placeholder).
**Allowed content** · `New(ctx, config.DatabaseConfig)` — pool construction, applying pool sizing/timeouts from config, and a startup ping.
**Forbidden content** · Any ORM or query builder, SQL statements, or business logic. Query construction belongs in `internal/repository`.

`New()` parses the DSN, applies `MaxConns`/`MinConns`/`MaxConnLifetime`/`ConnectTimeout`, opens the pool, and pings it so a bad DSN fails fast at startup. Repositories receive the pool and use it directly with hand-written SQL — no abstraction on top. In the dependency chain (`repository → database`) this package sits below the repository layer and imports only `internal/config` and pgx.
