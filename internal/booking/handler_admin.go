package booking

import (
	"math"
	"net/http"
	"strconv"

	"nidos/internal/auth"
	"nidos/internal/platform/httpx"
)

func (h *Handler) listForAdmin(w http.ResponseWriter, r *http.Request) {
	page := 1
	if text := r.URL.Query().Get("page"); text != "" {
		number, err := strconv.Atoi(text)
		// Un número enorme desbordaría el cálculo del desplazamiento.
		if err != nil || number > math.MaxInt32 {
			httpx.InvalidInput(w)
			return
		}
		page = number
	}

	user, _ := auth.UserFromContext(r.Context())
	result, err := h.service.ListForAdmin(r.Context(), user, page)
	if err != nil {
		writeError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, result)
}

func (h *Handler) cancelAsAdmin(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	user, _ := auth.UserFromContext(r.Context())
	booking, err := h.service.CancelAsAdmin(r.Context(), user, id)
	if err != nil {
		writeError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, booking)
}
