# Pattern: Service (business logic)

A service holds the business rules for one aggregate. It validates input, decides
*what should happen*, and delegates persistence to a repository — through an
interface **the service itself declares**, so it never imports a concrete
repository and can be unit-tested with a fake.

**Mirrors:** [`internal/service/user.go`](../internal/service/user.go).

## Skeleton

```go
package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/rundock-dev/go-template/internal/apperr"
	"github.com/rundock-dev/go-template/internal/domain"
)

// WidgetRepository is the persistence contract this service depends on. It is
// declared here, next to its consumer — not in the repository package.
type WidgetRepository interface {
	GetByID(ctx context.Context, id int64) (domain.Widget, error)
	Create(ctx context.Context, wgt domain.Widget) (domain.Widget, error)
}

// WidgetService implements widget-related business logic.
type WidgetService struct {
	repo WidgetRepository
}

// NewWidgetService constructs a WidgetService.
func NewWidgetService(repo WidgetRepository) *WidgetService {
	return &WidgetService{repo: repo}
}

// Get returns a widget by id, validating the input first.
func (s *WidgetService) Get(ctx context.Context, id int64) (domain.Widget, error) {
	if id <= 0 {
		return domain.Widget{}, apperr.New(apperr.KindInvalid, "id must be a positive integer")
	}
	return s.repo.GetByID(ctx, id)
}

// Create validates input and persists a new widget.
func (s *WidgetService) Create(ctx context.Context, name string) (domain.Widget, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return domain.Widget{}, apperr.New(apperr.KindInvalid, "name is required")
	}

	wgt, err := s.repo.Create(ctx, domain.Widget{Name: name})
	if err != nil {
		return domain.Widget{}, fmt.Errorf("service.WidgetService.Create: %w", err)
	}
	return wgt, nil
}
```

## Rules

- **The consumer owns the contract.** Declare the repository interface in the
  service package, listing only the methods this service actually uses. Do not
  import the concrete repository type.
- **Validate here, and only here.** Invalid input returns an `apperr` with the
  right `Kind` (usually `apperr.KindInvalid`) and a user-safe message.
- **Wrap downstream errors with context:** `fmt.Errorf("service.X.Y: %w", err)`.
  Let typed `apperr`s from the repository (e.g. `KindNotFound`) propagate up
  unchanged so the handler can map them.
- **`context.Context` is the first argument** and is propagated to the repository.
- **No transport and no SQL.** A service never touches `net/http` or the pgx pool —
  it works with domain types and its repository interface.
- **Unit-test it with a fake** implementing the interface (see
  [`user_test.go`](../internal/service/user_test.go)).
