# Pattern: HTTP handler

An HTTP handler translates between the transport (HTTP) and a service. It parses
the request, calls exactly one service method, and writes the result. That is all
it does.

**Mirrors:** [`internal/http/user_handler.go`](../internal/http/user_handler.go).

## Skeleton

```go
package http

import (
	"log/slog"
	"net/http"
	"strconv"

	"github.com/rundock-dev/go-template/internal/apperr"
	"github.com/rundock-dev/go-template/internal/service"
	"github.com/rundock-dev/go-template/pkg/respond"
	"github.com/go-chi/chi/v5"
)

// widgetHandler translates between HTTP and the service — nothing else.
type widgetHandler struct {
	svc *service.WidgetService
	log *slog.Logger
}

// register mounts this handler's routes on the router.
func (h *widgetHandler) register(r chi.Router) {
	r.Get("/widgets/{id}", h.get)
}

func (h *widgetHandler) get(w http.ResponseWriter, r *http.Request) {
	// 1. Parse & validate transport input only.
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, apperr.New(apperr.KindInvalid, "id must be an integer"))
		return
	}

	// 2. Delegate to the service — all rules live there.
	widget, err := h.svc.Get(r.Context(), id)
	if err != nil {
		writeError(w, err) // maps apperr.Kind → HTTP status, user-safe body
		return
	}

	// 3. Respond.
	respond.JSON(w, http.StatusOK, widget)
}
```

Register the handler in [`router.go`](../internal/http/router.go), inside the
`/api/v1` route group:

```go
r.Route("/api/v1", func(r chi.Router) {
	(&widgetHandler{svc: deps.WidgetService, log: deps.Log}).register(r)
})
```

## Rules

- **No business logic.** Validation of *meaning* (is this email valid, does this
  user exist) belongs in the service. The handler only checks that the request is
  well-formed at the transport level (e.g. "id is an integer").
- **No database access.** A handler calls a service, never a repository or the pool.
- **Errors go through `writeError`.** It is the single place the transport layer
  turns an `error` into an HTTP status and a user-safe JSON body — see
  [`response.go`](../internal/http/response.go). Do not hand-write status codes.
- **Use `pkg/respond`** to write success bodies.
- Keep the handler struct's dependencies explicit (the service, a logger) —
  no globals, no service locator.
