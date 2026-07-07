package worker

import (
	"context"
	"log/slog"
	"time"
)

// Heartbeat is an example worker that logs a tick on a fixed interval. It shows
// the standard shape: a ticker plus a select on ctx.Done() for clean shutdown.
type Heartbeat struct {
	log      *slog.Logger
	interval time.Duration
}

// NewHeartbeat constructs a Heartbeat worker.
func NewHeartbeat(log *slog.Logger, interval time.Duration) *Heartbeat {
	return &Heartbeat{log: log, interval: interval}
}

// Name implements Worker.
func (h *Heartbeat) Name() string { return "heartbeat" }

// Run implements Worker.
func (h *Heartbeat) Run(ctx context.Context) error {
	ticker := time.NewTicker(h.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			h.log.Debug("heartbeat tick")
		}
	}
}
