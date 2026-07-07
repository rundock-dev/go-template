# internal/worker — background workers and their manager

**Purpose** · Define the background-worker contract, a manager that runs workers concurrently, and an example worker.
**Owner** · Platform team (placeholder).
**Allowed content** · The `Worker` interface (`Name`, `Run`), the `Manager` (`NewManager`, `Start`), and example workers such as `Heartbeat`.
**Forbidden content** · HTTP handling, request-scoped logic, or global state; workers must not busy-loop or ignore cancellation.

A `Worker` runs until its context is cancelled; returning `ctx.Err()`/`context.Canceled` on cancellation is expected and not treated as failure. `Manager.Start(ctx)` runs each worker in its own goroutine and blocks until all have stopped, driven by the root context that the bootstrap cancels on SIGINT/SIGTERM — this is how workers wind down during graceful shutdown. `Heartbeat` shows the standard shape: a ticker plus a `select` on `ctx.Done()`. The package imports only `log/slog` and the standard library.
