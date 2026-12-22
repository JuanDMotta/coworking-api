package coworking

import (
	"errors"
	"net/http"

	"nidos/internal/platform/httpx"
)

// Handler atiende las rutas de coworkings.
type Handler struct {
	service *Service
}

// NewHandler crea el handler.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// Register añade las rutas al router.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/coworkings", h.list)
	mux.HandleFunc("GET /api/coworkings/{id}/branches", h.listBranches)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	coworkings, err := h.service.List(r.Context())
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, coworkings)
}

func (h *Handler) listBranches(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}

	branches, err := h.service.ListBranches(r.Context(), id)
	switch {
	case errors.Is(err, ErrNotFound):
		httpx.NotFound(w, r)
	case err != nil:
		httpx.InternalError(w, err)
	default:
		httpx.JSON(w, http.StatusOK, branches)
	}
}
