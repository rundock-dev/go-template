# Pattern: Middleware

Custom middleware wraps an `http.Handler`, does work before and/or after the next
handler runs, and passes the request on. This template's own middleware exists to
plug application types (structured logging, Prometheus metrics) into the request
path.

**Mirrors:** [`internal/http/middleware/middleware.go`](../internal/http/middleware/middleware.go).

## Skeleton

```go
package middleware

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
)

// Timing is an example middleware that records how long each request took. It
// returns a constructor so it can capture dependencies (here, a logger).
func Timing(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			// Wrap the writer so we can observe status and bytes after the fact.
			ww := chimw.NewWrapResponseWriter(w, r.ProtoMajor)

			next.ServeHTTP(ww, r) // call the next handler

			log.LogAttrs(r.Context(), slog.LevelInfo, "request timing",
				slog.String("method", r.Method),
				slog.String("route", chi.RouteContext(r.Context()).RoutePattern()),
				slog.Int("status", ww.Status()),
				slog.Duration("duration", time.Since(start)),
			)
		})
	}
}
```

Register it in [`router.go`](../internal/http/router.go) with `r.Use(...)`,
minding the order (middleware runs top to bottom):

```go
r.Use(appmw.Timing(deps.Log))
```

## Rules

- **Framework middleware comes from chi.** `RequestID`, `Recoverer`, `Compress`,
  `Timeout`, CORS, and similar are chi's — see the `chimw` / `cors` uses in
  `router.go`. Only add a package-local middleware when it needs an *application
  type* (a logger, the metrics registry).
- **Wrap the `ResponseWriter`** with `chimw.NewWrapResponseWriter` when you need
  the status code or byte count after `next` has run.
- **Always call `next.ServeHTTP`** (unless you are deliberately short-circuiting,
  e.g. auth rejection) and pass the wrapped writer through.
- **Return a constructor** — `func(deps) func(http.Handler) http.Handler` — so
  dependencies are injected explicitly, never read from globals.
- **Keep cardinality bounded** for metrics: label by the matched chi route pattern
  (`RouteContext(...).RoutePattern()`), not the raw request path.
