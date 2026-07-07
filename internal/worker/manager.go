package worker

import (
	"context"
	"errors"
	"log/slog"
	"sync"
)

// Manager runs a set of workers concurrently and waits for them all to stop.
type Manager struct {
	log     *slog.Logger
	workers []Worker
}

// NewManager constructs a Manager for the given workers.
func NewManager(log *slog.Logger, workers ...Worker) *Manager {
	return &Manager{log: log, workers: workers}
}

// Start runs every worker in its own goroutine and blocks until they have all
// returned — which happens when ctx is cancelled.
func (m *Manager) Start(ctx context.Context) {
	var wg sync.WaitGroup
	for _, w := range m.workers {
		wg.Add(1)
		go func(w Worker) {
			defer wg.Done()
			m.log.Info("worker started", "worker", w.Name())
			err := w.Run(ctx)
			switch {
			case err == nil, errors.Is(err, context.Canceled):
				m.log.Info("worker stopped", "worker", w.Name())
			default:
				m.log.Error("worker stopped with error", "worker", w.Name(), "error", err)
			}
		}(w)
	}
	wg.Wait()
}
