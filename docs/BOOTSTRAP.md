# Bootstrap and shutdown

All startup lives in one place: `run()` in `cmd/api/main.go`. `main()` is
deliberately thin — it calls `run()`, prints any error to stderr, and exits
non-zero. Because `run()` returns an error instead of calling `os.Exit`, every
deferred `Close()` still runs on the way out.

```go
func main() {
    if err := run(); err != nil {
        fmt.Fprintln(os.Stderr, "fatal:", err)
        os.Exit(1)
    }
}
```

## The ten-stage ladder

Each stage depends on the ones above it, so the order is fixed. Construction is
explicit: every dependency is built, then handed to the next stage as an argument.

| # | Stage | Builds | Why here |
|---|-------|--------|----------|
| 1 | **Config** | `config.Load()` → `*Config` | Nothing can be built without settings; this is the single source of truth. |
| 2 | **Logger** | `logger.New(cfg.Log)` → `*slog.Logger` | Needs config (level/format); everything after it logs. |
| 3 | **Metrics** | `metrics.New()` → `*Metrics` (if enabled) | Owns a registry the HTTP layer and middleware will use. |
| 4 | **Database** | `database.New(ctx, cfg.Database)` → pgx pool | Pings on startup so a bad DSN fails fast, before anything depends on it. |
| 5 | **Redis** | `redis.New(ctx, cfg.Redis)` → client | Pings on startup; readiness checks depend on it. |
| 6 | **Repositories** | `repository.NewUserRepository(db)` | Need the pool from stage 4. |
| 7 | **Services** | `service.NewUserService(userRepo)` | Need repositories from stage 6. |
| 8 | **HTTP** | `httpsrv.NewRouter(...)`, `httpsrv.NewServer(...)` | Needs config, logger, metrics, services, and the health checks. |
| 9 | **Workers** | `worker.NewManager(log, worker.NewHeartbeat(...))` | Background tasks; started after the server is wired. |
| 10 | **Graceful shutdown** | — | Unwinds the ladder in reverse when a signal arrives. |

The order matters: a stage can only be constructed once its inputs exist. Config
must precede the logger (which reads `cfg.Log`); the database and Redis must be
live before repositories and readiness checks reference them; services need
repositories; the router needs services, metrics, and the dependency checks.

## Explicit dependency passing

Nothing is fetched from a global. Dependencies arrive as function arguments or as
fields on a small `Deps` struct. The router is a good example:

```go
router := httpsrv.NewRouter(httpsrv.RouterDeps{
    Config:      cfg.HTTP,
    Log:         log,
    Metrics:     mx,            // may be nil when metrics are disabled
    MetricsPath: cfg.Metrics.Path,
    UserService: userSvc,
    Checks: []httpsrv.HealthCheck{
        {Name: "database", Check: func(ctx context.Context) error { return db.Ping(ctx) }},
        {Name: "redis",    Check: func(ctx context.Context) error { return rdb.Ping(ctx).Err() }},
    },
})
```

The readiness checks are closures over `db` and `rdb`, so the health handler
verifies the real, already-connected dependencies without importing them.

## Graceful shutdown

Shutdown is signal-driven. The root context is created with
`signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)`, so
a `SIGINT` or `SIGTERM` cancels `ctx`.

The server and workers run in their own goroutines. `run()` then blocks on a
`select`:

- **`ctx.Done()`** — a shutdown signal arrived; log and proceed to unwind.
- **`serverErr`** — the HTTP server failed fatally; return the error.

On shutdown the ladder unwinds in reverse:

1. `stop()` stops trapping signals and cancels `ctx`, which tells workers to wind down.
2. A fresh `shutdownCtx` with `cfg.HTTP.ShutdownTimeout` bounds the drain.
3. `server.Shutdown(shutdownCtx)` drains in-flight HTTP requests.
4. `<-workersDone` waits for the worker manager to finish (its `WaitGroup` returns
   once every worker sees the cancelled context and stops).
5. Deferred `db.Close()` and `rdb.Close()` release the pools last, in reverse
   construction order.

The result: no request is dropped mid-flight, workers stop cleanly, and every
resource is released even when startup fails partway.
