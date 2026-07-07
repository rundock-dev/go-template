# internal/http/middleware — custom HTTP middleware

**Purpose** · Application-specific middleware that needs the app's own types — structured request logging and Prometheus request metrics.
**Owner** · Platform team (placeholder).
**Allowed content** · `RequestLogger(*slog.Logger)` and `Metrics(*metrics.Metrics)`, each returning a standard `func(http.Handler) http.Handler`.
**Forbidden content** · Business logic, database access, or re-implementing generic middleware that chi already provides.

Framework middleware (RequestID, Recoverer, Compress, Timeout, CORS, …) comes from chi and is wired in the router; this package adds only the pieces that need application dependencies. `RequestLogger` emits one structured line per request including chi's request id; `Metrics` records count and latency labelled by the matched chi route pattern (not the raw path) to keep cardinality bounded. It imports `internal/metrics`, chi, and slog — never a service, repository, or database.
