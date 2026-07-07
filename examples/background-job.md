# Pattern: Background job

A background job is not a separate binary — it is a `Worker` implementation
registered with the `Manager` and run inside the API process. Use this pattern for
recurring work (polling a queue, expiring rows, sending due notifications) that
should start with the service and stop cleanly on shutdown.

**Mirrors:** the [`internal/worker/`](../internal/worker/) package —
[`worker.go`](../internal/worker/worker.go) (contract),
[`heartbeat.go`](../internal/worker/heartbeat.go) (example),
[`manager.go`](../internal/worker/manager.go) (runner).

## 1. Implement `Worker`

A job is any type satisfying the `Worker` interface (`Name() string`,
`Run(ctx) error`). Give it the dependencies it needs — a logger and, typically, a
service to do the real work — and drive it from a ticker with a `select` on
`ctx.Done()`. See [worker.md](worker.md) for the full ticker skeleton.

```go
package worker

import (
	"context"
	"errors"
	"log/slog"
	"time"
)

// ExpireTokens is a background job that periodically expires stale tokens.
type ExpireTokens struct {
	log      *slog.Logger
	svc      TokenService // a service interface this job depends on
	interval time.Duration
}

func NewExpireTokens(log *slog.Logger, svc TokenService, interval time.Duration) *ExpireTokens {
	return &ExpireTokens{log: log, svc: svc, interval: interval}
}

func (j *ExpireTokens) Name() string { return "expire-tokens" }

func (j *ExpireTokens) Run(ctx context.Context) error {
	ticker := time.NewTicker(j.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err() // clean shutdown
		case <-ticker.C:
			if err := j.svc.ExpireDue(ctx); err != nil {
				// Log and keep going — one failed tick must not kill the loop.
				if errors.Is(err, context.Canceled) {
					return err
				}
				j.log.Error("expire tokens tick failed", "error", err)
			}
		}
	}
}
```

## 2. Register it with the Manager

Add the job to the `NewManager` call in [`cmd/api/main.go`](../cmd/api/main.go), at
the "Workers" rung of the bootstrap ladder — after the services it depends on are
constructed:

```go
// 9. Workers
workers := worker.NewManager(log,
	worker.NewHeartbeat(log, 30*time.Second),
	worker.NewExpireTokens(log, tokenSvc, time.Minute), // <- new job
)
```

The `Manager` runs each registered worker in its own goroutine and blocks until
they all return on shutdown.

## Rules

- **A job is a `Worker`.** Do not spin up ad-hoc goroutines in `main` or elsewhere —
  register with the `Manager` so lifecycle and shutdown are handled uniformly.
- **Respect `ctx` cancellation.** Return `ctx.Err()` promptly on `ctx.Done()`, and
  pass `ctx` into every service/DB call so in-flight work is cut off at shutdown.
- **Do the work in a service, not the worker.** The worker owns the *schedule*; the
  business logic lives behind a service interface (declared where it is consumed).
- **Handle per-tick errors, don't crash the loop.** Log a failed tick and continue;
  only return when the context is cancelled or the failure is genuinely fatal. The
  `Manager` logs a non-cancellation return as a worker error.
- **Retries and back-off** belong inside the tick (bounded retry around the unit of
  work), not by letting `Run` return and hoping to be restarted — the `Manager`
  does not restart workers.
- Keep each unit of work **idempotent** so a retry or overlapping tick is safe.
