// Package worker defines the background-worker contract and a manager that runs
// workers with an explicit lifecycle and context-based cancellation. Workers
// stop when the context is cancelled during graceful shutdown.
package worker

import "context"

// Worker is a long-running background task.
type Worker interface {
	// Name identifies the worker in logs.
	Name() string
	// Run executes the worker until ctx is cancelled or a fatal error occurs.
	// Returning ctx.Err() on cancellation is expected and not treated as failure.
	Run(ctx context.Context) error
}
