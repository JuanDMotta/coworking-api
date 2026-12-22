package booking

import (
	"errors"
	"log/slog"
	"net/http"

	"nidos/internal/auth"
	"nidos/internal/platform/httpx"
)

// Handler atiende las rutas de reservas.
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
	mux.HandleFunc("GET /api/spaces/{id}/availability", h.availability)
	mux.HandleFunc("GET /api/verifications/{code}", h.verify)
	mux.Handle("POST /api/bookings", h.requireAuth(http.HandlerFunc(h.create)))
	mux.Handle("GET /api/bookings", h.requireAuth(http.HandlerFunc(h.list)))
	mux.Handle("GET /api/bookings/{id}", h.requireAuth(http.HandlerFunc(h.get)))
	mux.Handle("DELETE /api/bookings/{id}", h.requireAuth(http.HandlerFunc(h.cancel)))
	mux.Handle("GET /api/bookings/{id}/qr", h.requireAuth(http.HandlerFunc(h.qr)))
	mux.Handle("PUT /api/bookings/{id}/services", h.requireAuth(http.HandlerFunc(h.changeServices)))
	mux.Handle("GET /api/admin/bookings", h.requireAuth(http.HandlerFunc(h.listForAdmin)))
	mux.Handle("DELETE /api/admin/bookings/{id}", h.requireAuth(http.HandlerFunc(h.cancelAsAdmin)))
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

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	bookings, err := h.service.List(r.Context(), user)
	if err != nil {
		writeError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, bookings)
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	user, _ := auth.UserFromContext(r.Context())
	booking, err := h.service.Get(r.Context(), user, id)
	if err != nil {
		writeError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, booking)
}

func (h *Handler) cancel(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	user, _ := auth.UserFromContext(r.Context())
	booking, err := h.service.Cancel(r.Context(), user, id)
	if err != nil {
		writeError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, booking)
}

func (h *Handler) changeServices(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	var request struct {
		Services []ServiceRequest `json:"services"`
	}
	if !httpx.DecodeJSON(w, r, &request) {
		return
	}
	user, _ := auth.UserFromContext(r.Context())
	booking, err := h.service.ChangeServices(r.Context(), user, id, request.Services)
	if err != nil {
		writeError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, booking)
}

func (h *Handler) qr(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	user, _ := auth.UserFromContext(r.Context())
	booking, err := h.service.Get(r.Context(), user, id)
	if err != nil {
		writeError(w, r, err)
		return
	}
	image, err := encodeQR(booking.VerificationURL)
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	if _, err := w.Write(image); err != nil {
		slog.Error("write qr", "error", err)
	}
}

func (h *Handler) verify(w http.ResponseWriter, r *http.Request) {
	verification, err := h.service.Verify(r.Context(), r.PathValue("code"))
	if err != nil {
		writeError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, verification)
}

// writeError traduce los errores del dominio a respuestas HTTP.
func writeError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, ErrSpaceNotFound), errors.Is(err, ErrNotFound):
		httpx.NotFound(w, r)
	case errors.Is(err, ErrInvalidInput):
		httpx.InvalidInput(w)
	case errors.Is(err, ErrForbidden):
		httpx.Forbidden(w)
	case errors.Is(err, ErrOutsideOpeningHours):
		httpx.Error(w, http.StatusBadRequest, "OUTSIDE_OPENING_HOURS", "The booking is outside opening hours.")
	case errors.Is(err, ErrInPast):
		httpx.Error(w, http.StatusBadRequest, "BOOKING_IN_PAST", "The booking must start in the future.")
	case errors.Is(err, ErrTooFar):
		httpx.Error(w, http.StatusBadRequest, "BOOKING_TOO_FAR", "Bookings can be made up to 30 days in advance.")
	case errors.Is(err, ErrSlotTaken):
		httpx.Error(w, http.StatusConflict, "SLOT_TAKEN", "This time slot is already booked.")
	case errors.Is(err, ErrAlreadyCancelled):
		httpx.Error(w, http.StatusConflict, "ALREADY_CANCELLED", "This booking is already cancelled.")
	case errors.Is(err, ErrCancelTooLate):
		httpx.Error(w, http.StatusConflict, "CANCEL_TOO_LATE",
			"Bookings can be cancelled up to one minute before they start.")
	case errors.Is(err, ErrServiceNotInBranch):
		httpx.Error(w, http.StatusBadRequest, "SERVICE_NOT_IN_BRANCH", "The service is not available at this branch.")
	case errors.Is(err, ErrChangeTooLate):
		httpx.Error(w, http.StatusConflict, "CHANGE_TOO_LATE", "This booking can no longer be changed.")
	case errors.Is(err, ErrBookingEnded):
		httpx.Error(w, http.StatusConflict, "BOOKING_ENDED", "This booking has already ended.")
	default:
		httpx.InternalError(w, err)
	}
}
