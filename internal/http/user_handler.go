package http

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/rundock-dev/go-template/internal/apperr"
	"github.com/rundock-dev/go-template/internal/service"
	"github.com/rundock-dev/go-template/pkg/respond"
	"github.com/go-chi/chi/v5"
)

// userHandler is an example HTTP handler. It only translates between HTTP and
// the service — all validation and business rules live in the service.
type userHandler struct {
	svc *service.UserService
	log *slog.Logger
}

func (h *userHandler) register(r chi.Router) {
	r.Get("/users/{id}", h.get)
	r.Post("/users", h.create)
}

func (h *userHandler) get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, apperr.New(apperr.KindInvalid, "id must be an integer"))
		return
	}

	u, err := h.svc.Get(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	respond.JSON(w, http.StatusOK, u)
}

func (h *userHandler) create(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email string `json:"email"`
		Name  string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, apperr.New(apperr.KindInvalid, "invalid JSON body"))
		return
	}

	u, err := h.svc.Create(r.Context(), req.Email, req.Name)
	if err != nil {
		writeError(w, err)
		return
	}
	respond.JSON(w, http.StatusCreated, u)
}
