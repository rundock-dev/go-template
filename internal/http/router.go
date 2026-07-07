package http

import (
	"log/slog"
	"net/http"

	"github.com/rundock-dev/go-template/internal/config"
	appmw "github.com/rundock-dev/go-template/internal/http/middleware"
	"github.com/rundock-dev/go-template/internal/metrics"
	"github.com/rundock-dev/go-template/internal/service"
	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

// RouterDeps are the explicit dependencies of the HTTP router. Everything the
// router needs is passed in — there is no global state or service locator.
type RouterDeps struct {
	Config      config.HTTPConfig
	Log         *slog.Logger
	Metrics     *metrics.Metrics // may be nil when metrics are disabled
	MetricsPath string
	UserService *service.UserService
	Checks      []HealthCheck
}

// NewRouter builds the application's HTTP handler with middleware, health,
// metrics, and API routes mounted.
func NewRouter(deps RouterDeps) http.Handler {
	r := chi.NewRouter()

	// Standard middleware stack (order matters).
	r.Use(chimw.RequestID)
	// chi's RealIP is intentionally omitted: it trusts client-supplied headers
	// (X-Forwarded-For / X-Real-IP) and is spoofable. If you run behind a trusted
	// proxy, parse the forwarded header explicitly against your proxy's contract.
	r.Use(chimw.Recoverer)
	r.Use(chimw.Timeout(deps.Config.WriteTimeout))
	r.Use(chimw.Compress(5))
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   deps.Config.CORSAllowedOrigins,
		AllowedMethods:   []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodOptions},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-Request-Id"},
		ExposedHeaders:   []string{"X-Request-Id"},
		AllowCredentials: false,
		MaxAge:           300,
	}))
	r.Use(appmw.RequestLogger(deps.Log))
	if deps.Metrics != nil {
		r.Use(appmw.Metrics(deps.Metrics))
	}

	// Health / readiness / liveness.
	h := &healthHandler{checks: deps.Checks}
	r.Get("/livez", h.live)
	r.Get("/healthz", h.live)
	r.Get("/readyz", h.ready)

	// Metrics endpoint.
	if deps.Metrics != nil && deps.MetricsPath != "" {
		r.Handle(deps.MetricsPath, deps.Metrics.Handler())
	}

	// API v1.
	r.Route("/api/v1", func(r chi.Router) {
		(&userHandler{svc: deps.UserService, log: deps.Log}).register(r)
	})

	return r
}
