package addon

import (
	"errors"
	"net/http"

	"nidos/internal/platform/httpx"
)

// Handler atiende las rutas de servicios adicionales.
type Handler struct {
	service     *Service
	requireAuth httpx.Middleware
}

// NewHandler crea el handler.
func NewHandler(service *Service, requireAuth httpx.Middleware) *Handler {
	return &Handler{service: service, requireAuth: requireAuth}
}

// Register añade las rutas al router.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/branches/{id}/services", h.listByBranch)
	mux.Handle("POST /api/branches/{id}/services", h.requireAuth(http.HandlerFunc(h.create)))
	mux.Handle("PUT /api/services/{id}", h.requireAuth(http.HandlerFunc(h.update)))
	mux.Handle("DELETE /api/services/{id}", h.requireAuth(http.HandlerFunc(h.deactivate)))
	mux.Handle("POST /api/services/{id}/reactivate", h.requireAuth(http.HandlerFunc(h.reactivate)))
	mux.Handle("GET /api/admin/branches/{id}/services", h.requireAuth(http.HandlerFunc(h.listForAdmin)))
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
