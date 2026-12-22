package space

import (
	"errors"
	"net/http"

	"nidos/internal/platform/httpx"
)

// Handler atiende las rutas de espacios.
type Handler struct {
	service *Service
}

// NewHandler crea el handler.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// Register añade las rutas al router.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/branches/{id}/spaces", h.listByBranch)
	mux.HandleFunc("GET /api/spaces/{id}", h.get)
}

func (h *Handler) listByBranch(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	spaces, err := h.service.ListByBranch(r.Context(), id)
	respond(w, r, spaces, err)
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	s, err := h.service.Get(r.Context(), id)
	respond(w, r, s, err)
}

// respond traduce el resultado del service a una respuesta HTTP.
func respond(w http.ResponseWriter, r *http.Request, body any, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		httpx.NotFound(w, r)
	case err != nil:
		httpx.InternalError(w, err)
	default:
		httpx.JSON(w, http.StatusOK, body)
	}
}
