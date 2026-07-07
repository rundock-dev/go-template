# AI_BOOTSTRAP.md — How the app starts and stops

The entry point is `cmd/api/main.go`. `main()` is deliberately thin: it calls `run()`
and, on error, writes to stderr and exits non-zero. All construction happens in `run()`
so that deferred cleanup and graceful shutdown always execute.

Every dependency is constructed **explicitly** and **passed down**. There is no DI
framework, service locator, or global state. Read the whole ladder before inserting a
new stage — order matters, and later stages depend on earlier ones.

## The root context

`run()` opens with a signal-aware root context:

```go
ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
defer stop()
```

`ctx` threads through construction and drives graceful shutdown when a signal arrives.

## The ladder (construction order)

1. **Config** — `config.Load()`. Reads the environment once into a typed struct. Fails
   fast on invalid config. Nothing else reads the environment.
2. **Logger** — `logger.New(cfg.Log)`. Returns an `slog.Logger` (JSON in prod, text in
   dev). Passed explicitly to everything that logs — there is no global logger.
3. **Metrics** — when `cfg.Metrics.Enabled`, `metrics.New()` builds a component with its
   own Prometheus registry. May be `nil` when disabled; downstream code guards for that.
4. **Database** — `database.New(ctx, cfg.Database)` opens the pgx pool. `defer db.Close()`.
5. **Redis** — `redis.New(ctx, cfg.Redis)` opens the client. Close is deferred.
6. **Repositories** — construct each repository over the pool, e.g.
   `repository.NewUserRepository(db)`.
7. **Services** — construct each service over its repositories, e.g.
   `service.NewUserService(userRepo)`. Services take the interfaces they declare.
8. **HTTP** — build the router with `httpsrv.NewRouter(httpsrv.RouterDeps{...})`, passing
   config, logger, metrics, services, and the health `Checks` (database/redis pings),
   then `httpsrv.NewServer(cfg.HTTP, log, router)`.
9. **Workers** — `worker.NewManager(log, worker.NewHeartbeat(...))`. The server starts in
   a goroutine (`server.Start()`); the manager starts in a goroutine (`workers.Start(ctx)`).
10. **Graceful shutdown** — `run()` blocks on `select` over `ctx.Done()` (signal) and a
    fatal server error. On shutdown it calls `stop()`, opens a timeout context
    (`cfg.HTTP.ShutdownTimeout`), calls `server.Shutdown(shutdownCtx)`, then waits for
    workers to finish (`<-workersDone`) before returning nil.

## Shutdown sequence (reverse of startup)

1. A SIGINT/SIGTERM (or fatal server error) unblocks the `select`.
2. `stop()` stops trapping signals and cancels `ctx`, signalling workers to wind down.
3. `server.Shutdown(shutdownCtx)` drains in-flight HTTP requests within the timeout.
4. Wait on `workersDone` so workers exit cleanly.
5. Deferred closers run in reverse order: Redis, then the database pool.
6. `run()` returns `nil`; `main()` exits 0.

## Adding a new stage safely

- Insert it at the **correct rung** — after everything it depends on, before everything
  that depends on it (repos before services, services before HTTP).
- Construct it explicitly and pass it down; do not reach for globals or `init()`.
- If it holds a resource, `defer` its close **immediately** after successful construction
  so cleanup ordering stays correct.
- If it must stop on shutdown, ensure it observes `ctx` cancellation (workers) or is
  drained explicitly (servers).
- If it is optional (like metrics), allow a `nil` value and guard downstream use.
- Wire any new health dependency into the router's `Checks`.
