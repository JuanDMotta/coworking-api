package booking

import (
	"errors"
	"net/http"

	"nidos/internal/auth"
	"nidos/internal/platform/httpx"
)

// Middleware protege una ruta.
type Middleware func(http.Handler) http.Handler

// Handler atiende las rutas de reservas.
type Handler struct {
	service     *Service
	requireAuth Middleware
}

// NewHandler crea el handler.
func NewHandler(service *Service, requireAuth Middleware) *Handler {
	return &Handler{service: service, requireAuth: requireAuth}
}

// Register añade las rutas al router.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/spaces/{id}/availability", h.availability)
	mux.Handle("POST /api/bookings", h.requireAuth(http.HandlerFunc(h.create)))
}

func (h *Handler) availability(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	slots, err := h.service.Availability(r.Context(), id, r.URL.Query().Get("date"))
	if err != nil {
		writeError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, slots)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	// requireAuth siempre deja el usuario; si faltara, el rol vacío da 403.
	user, _ := auth.UserFromContext(r.Context())

	var request Request
	if !httpx.DecodeJSON(w, r, &request) {
		return
	}
	booking, err := h.service.Create(r.Context(), user, request)
	if err != nil {
		writeError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, booking)
}

// writeError traduce los errores del dominio a respuestas HTTP.
func writeError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, ErrSpaceNotFound):
		httpx.NotFound(w, r)
	case errors.Is(err, ErrInvalidInput):
		httpx.InvalidInput(w)
	case errors.Is(err, ErrForbidden):
		httpx.Error(w, http.StatusForbidden, "FORBIDDEN", "You do not have permission to do this.")
	case errors.Is(err, ErrOutsideOpeningHours):
		httpx.Error(w, http.StatusBadRequest, "OUTSIDE_OPENING_HOURS", "The booking is outside opening hours.")
	case errors.Is(err, ErrInPast):
		httpx.Error(w, http.StatusBadRequest, "BOOKING_IN_PAST", "The booking must start in the future.")
	case errors.Is(err, ErrTooFar):
		httpx.Error(w, http.StatusBadRequest, "BOOKING_TOO_FAR", "Bookings can be made up to 30 days in advance.")
	case errors.Is(err, ErrSlotTaken):
		httpx.Error(w, http.StatusConflict, "SLOT_TAKEN", "This time slot is already booked.")
	default:
		httpx.InternalError(w, err)
	}
}
