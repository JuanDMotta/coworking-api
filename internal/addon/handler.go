package addon

import (
	"errors"
	"net/http"

	"nidos/internal/platform/httpx"
)

// Handler atiende las rutas de servicios adicionales.
type Handler struct {
	service *Service
}

// NewHandler crea el handler.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// Register añade las rutas al router.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/branches/{id}/services", h.listByBranch)
}

func (h *Handler) listByBranch(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	addons, err := h.service.ListByBranch(r.Context(), id)
	switch {
	case errors.Is(err, ErrBranchNotFound):
		httpx.NotFound(w, r)
	case err != nil:
		httpx.InternalError(w, err)
	default:
		httpx.JSON(w, http.StatusOK, addons)
	}
}
