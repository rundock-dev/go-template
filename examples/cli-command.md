# Pattern: CLI command / binary

Every executable lives in its own `cmd/<name>` directory as `package main`. The
`main()` function is deliberately thin: it calls `run()` and maps any error to a
non-zero exit, so cleanup (deferred closes, shutdown) always runs. All the real
work — explicit, ordered setup — happens in `run()`.

**Mirrors:** [`cmd/api/main.go`](../cmd/api/main.go).

## Skeleton

Create `cmd/reindex/main.go`:

```go
// Command reindex rebuilds the search index and exits.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/rundock-dev/go-template/internal/config"
	"github.com/rundock-dev/go-template/internal/database"
	"github.com/rundock-dev/go-template/internal/logger"
)

func main() {
	if err := run(); err != nil {
		// The logger may not exist yet if config/logging failed, so use stderr.
		fmt.Fprintln(os.Stderr, "fatal:", err)
		os.Exit(1)
	}
}

func run() error {
	// Root context is cancelled on SIGINT/SIGTERM.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Explicit setup, in order — each stage passed to the next.
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	log := logger.New(cfg.Log)

	db, err := database.New(ctx, cfg.Database)
	if err != nil {
		return fmt.Errorf("connect database: %w", err)
	}
	defer db.Close()

	// ... the command's actual work, using ctx, log, db ...
	log.Info("reindex complete")
	return nil
}
```

## Rules

- **One directory per binary** under `cmd/`, each `package main`. The directory
  name is the binary name.
- **`main()` stays thin:** call `run() error`, print to `stderr` and `os.Exit(1)`
  on failure. Do not call `os.Exit` deep inside logic — return an error so
  `defer`s run.
- **Build the bootstrap ladder in `run()`**, constructing each dependency
  explicitly and passing it to the next stage. No DI framework, no globals. See
  **AI_BOOTSTRAP.md** for the full ladder used by `cmd/api`.
- **Read the environment only via `internal/config`** (`config.Load()`) — never
  reach for `os.Getenv` yourself.
- **Wire cancellation through `context.Context`** from `signal.NotifyContext` so
  the command shuts down cleanly on a signal.
- A long-running background task is not a new binary — it is a `Worker` registered
  with the `Manager`. See [worker.md](worker.md) and
  [background-job.md](background-job.md).
