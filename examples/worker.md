# Pattern: Worker

A worker is a long-running background task. It implements the `Worker` interface
and runs until its context is cancelled during graceful shutdown. The standard
shape is a `time.Ticker` plus a `select` on `ctx.Done()`.

**Mirrors:** [`internal/worker/heartbeat.go`](../internal/worker/heartbeat.go).
The contract is in [`worker.go`](../internal/worker/worker.go); the runner is
[`manager.go`](../internal/worker/manager.go).

## The interface

```go
// Worker is a long-running background task.
type Worker interface {
	Name() string             // identifies the worker in logs
	Run(ctx context.Context) error // runs until ctx is cancelled or a fatal error
}
```

Returning `ctx.Err()` on cancellation is expected and is **not** treated as a
failure by the `Manager`.

## Skeleton

```go
package worker

import (
	"context"
	"log/slog"
	"time"
)

// Reaper is an example worker that does periodic work on a fixed interval.
type Reaper struct {
	log      *slog.Logger
	interval time.Duration
}

// NewReaper constructs a Reaper worker.
func NewReaper(log *slog.Logger, interval time.Duration) *Reaper {
	return &Reaper{log: log, interval: interval}
}

// Name implements Worker.
func (r *Reaper) Name() string { return "reaper" }

// Run implements Worker.
func (r *Reaper) Run(ctx context.Context) error {
	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err() // clean shutdown; not an error
		case <-ticker.C:
			// do the periodic work here
			r.log.Debug("reaper tick")
		}
	}
}
```

## Registering it

Workers are registered with the `Manager` in
[`cmd/api/main.go`](../cmd/api/main.go), at the "Workers" rung of the bootstrap
ladder. Add yours to the `NewManager` call:

```go
// 9. Workers
workers := worker.NewManager(log,
	worker.NewHeartbeat(log, 30*time.Second),
	worker.NewReaper(log, 5*time.Minute), // <- new worker
)
```

The `Manager` runs each worker in its own goroutine and blocks until they all
return, which happens when the root context is cancelled on `SIGINT`/`SIGTERM`.

## Rules

- **Implement `Worker` fully:** a `Name()` for logs and a `Run(ctx)` loop.
- **Respect cancellation.** Always `select` on `ctx.Done()` and return `ctx.Err()`
  promptly so shutdown is clean and bounded.
- **Always `defer ticker.Stop()`** to avoid leaking the ticker.
- **Log through the injected `*slog.Logger`** — no global logger.
- Keep the worker's work small and idempotent; see
  [background-job.md](background-job.md) for retry and error-handling guidance.
