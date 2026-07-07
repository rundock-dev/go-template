package http

import (
	"context"
	"net/http"

	"github.com/rundock-dev/go-template/pkg/respond"
)

// HealthCheck reports the readiness of a single dependency.
type HealthCheck struct {
	Name  string
	Check func(ctx context.Context) error
}

type healthHandler struct {
	checks []HealthCheck
}

// live reports process liveness. It never touches dependencies, so it stays
// green as long as the process can serve requests.
func (h *healthHandler) live(w http.ResponseWriter, _ *http.Request) {
	respond.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// ready runs every dependency check and returns 503 if any fail.
func (h *healthHandler) ready(w http.ResponseWriter, r *http.Request) {
	results := make(map[string]string, len(h.checks))
	status := http.StatusOK
	for _, c := range h.checks {
		if err := c.Check(r.Context()); err != nil {
			results[c.Name] = "unavailable: " + err.Error()
			status = http.StatusServiceUnavailable
			continue
		}
		results[c.Name] = "ok"
	}

	overall := "ready"
	if status != http.StatusOK {
		overall = "not_ready"
	}
	respond.JSON(w, status, map[string]any{"status": overall, "checks": results})
}
