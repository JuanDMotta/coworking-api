package space

import (
	"errors"
	"net/http"

	"nidos/internal/platform/httpx"
)

// Handler atiende las rutas de espacios.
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
	mux.HandleFunc("GET /api/branches/{id}/spaces", h.listByBranch)
	mux.HandleFunc("GET /api/spaces/{id}", h.get)
	mux.HandleFunc("GET /api/spaces/{id}/image", h.image)
	mux.Handle("PUT /api/spaces/{id}/image", h.requireAuth(http.HandlerFunc(h.setImage)))
	mux.Handle("POST /api/branches/{id}/spaces", h.requireAuth(http.HandlerFunc(h.create)))
	mux.Handle("PUT /api/spaces/{id}", h.requireAuth(http.HandlerFunc(h.update)))
	mux.Handle("DELETE /api/spaces/{id}", h.requireAuth(http.HandlerFunc(h.deactivate)))
	mux.Handle("POST /api/spaces/{id}/reactivate", h.requireAuth(http.HandlerFunc(h.reactivate)))
	mux.Handle("GET /api/admin/branches/{id}/spaces", h.requireAuth(http.HandlerFunc(h.listForAdmin)))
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
	if err != nil {
		writeError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, body)
}

// writeError traduce los errores del dominio a respuestas HTTP.
func writeError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		httpx.NotFound(w, r)
	case errors.Is(err, ErrForbidden):
		httpx.Forbidden(w)
	case errors.Is(err, ErrInvalidInput):
		httpx.InvalidInput(w)
	case errors.Is(err, ErrImageTooLarge):
		httpx.Error(w, http.StatusRequestEntityTooLarge, "IMAGE_TOO_LARGE", "The image must be 2 MB or less.")
	case errors.Is(err, ErrInvalidImage):
		httpx.Error(w, http.StatusBadRequest, "INVALID_IMAGE", "Only JPEG and PNG images are allowed.")
	default:
		httpx.InternalError(w, err)
	}
}
