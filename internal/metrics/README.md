# internal/metrics — Prometheus registry and HTTP request metrics

**Purpose** · Own a private Prometheus registry and the application's HTTP request metrics, and expose them over HTTP.
**Owner** · Platform team (placeholder).
**Allowed content** · The `Metrics` type, `New()`, `Handler()`, and `ObserveRequest(method, route, status, d)`; collector registration.
**Forbidden content** · Using Prometheus' global default registry or `MustRegister` on it; global mutable metric state.

`New()` builds an explicit `prometheus.NewRegistry()` (never the global default, so tests and multiple instances never collide), registers Go runtime, process, and HTTP collectors, and returns the value. `Handler()` serves the registry at the configured path; the metrics middleware calls `ObserveRequest` per request. The `*Metrics` is constructed in the bootstrap and passed explicitly to the router and middleware — no global state.
