# Pattern: Repository (SQL over pgx)

A repository is the persistence layer for one aggregate: hand-written SQL over the
pgx pool, mapping rows to domain types. It contains no business logic, and it
translates "not found" into a typed `apperr` so the layers above stay
storage-agnostic.

**Mirrors:** [`internal/repository/user.go`](../internal/repository/user.go).

## Skeleton

```go
package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/rundock-dev/go-template/internal/apperr"
	"github.com/rundock-dev/go-template/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// WidgetRepository provides access to the widgets table.
type WidgetRepository struct {
	pool *pgxpool.Pool
}

// NewWidgetRepository constructs a WidgetRepository backed by the given pool.
func NewWidgetRepository(pool *pgxpool.Pool) *WidgetRepository {
	return &WidgetRepository{pool: pool}
}

// GetByID returns the widget with the given id, or a KindNotFound apperr.
func (r *WidgetRepository) GetByID(ctx context.Context, id int64) (domain.Widget, error) {
	const query = `SELECT id, name, created_at, updated_at FROM widgets WHERE id = $1`

	var wgt domain.Widget
	err := r.pool.QueryRow(ctx, query, id).
		Scan(&wgt.ID, &wgt.Name, &wgt.CreatedAt, &wgt.UpdatedAt)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return domain.Widget{}, apperr.New(apperr.KindNotFound, "widget not found")
	case err != nil:
		return domain.Widget{}, fmt.Errorf("repository.WidgetRepository.GetByID: %w", err)
	}
	return wgt, nil
}

// Create inserts a new widget and returns it with its generated fields populated.
func (r *WidgetRepository) Create(ctx context.Context, wgt domain.Widget) (domain.Widget, error) {
	const query = `
		INSERT INTO widgets (name)
		VALUES ($1)
		RETURNING id, created_at, updated_at`

	err := r.pool.QueryRow(ctx, query, wgt.Name).
		Scan(&wgt.ID, &wgt.CreatedAt, &wgt.UpdatedAt)
	if err != nil {
		return domain.Widget{}, fmt.Errorf("repository.WidgetRepository.Create: %w", err)
	}
	return wgt, nil
}
```

## Rules

- **Hand-written SQL, no ORM.** Keep each statement in a `const query` next to the
  call. Use positional placeholders (`$1`, `$2`, …) — never string interpolation.
- **Map not-found to `apperr`.** `errors.Is(err, pgx.ErrNoRows)` becomes
  `apperr.New(apperr.KindNotFound, …)`; every other error is wrapped with context.
- **No business logic.** A repository reads and writes rows. Decisions,
  validation, and orchestration belong in the service.
- **`context.Context` first**, passed straight to `QueryRow` / `Exec`.
- **Return domain types**, not row structs or DB-specific types.
- Column changes come with a migration under `migrations/` (`make migrate-create`).
- DB-touching code gets an integration test under `test/integration` behind
  `//go:build integration` (see [`test/`](../test/)).
