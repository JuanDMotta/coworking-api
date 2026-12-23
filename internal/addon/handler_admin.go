package addon

import (
	"errors"
	"net/http"

	"nidos/internal/auth"
	"nidos/internal/platform/httpx"
)

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	branchID, user, input, ok := readAdminRequest(w, r)
	if !ok {
		return
	}
	addon, err := h.service.Create(r.Context(), user, branchID, input)
	if err != nil {
		writeError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, addon)
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	id, user, input, ok := readAdminRequest(w, r)
	if !ok {
		return
	}
	addon, err := h.service.Update(r.Context(), user, id, input)
	if err != nil {
		writeError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, addon)
}

func (h *Handler) deactivate(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	user, _ := auth.UserFromContext(r.Context())
	if err := h.service.Deactivate(r.Context(), user, id); err != nil {
		writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) listForAdmin(w http.ResponseWriter, r *http.Request) {
	branchID, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	user, _ := auth.UserFromContext(r.Context())
	addons, err := h.service.ListForAdmin(r.Context(), user, branchID)
	if err != nil {
		writeError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, addons)
}

func (h *Handler) reactivate(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	user, _ := auth.UserFromContext(r.Context())
	if err := h.service.Reactivate(r.Context(), user, id); err != nil {
		writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// readAdminRequest lee el id de la ruta, el usuario y el cuerpo.
func readAdminRequest(w http.ResponseWriter, r *http.Request) (int64, auth.User, Input, bool) {
	var input Input
	id, ok := httpx.PathID(w, r)
	if !ok || !httpx.DecodeJSON(w, r, &input) {
		return 0, auth.User{}, input, false
	}
	user, _ := auth.UserFromContext(r.Context())
	return id, user, input, true
}

// writeError traduce los errores del dominio a respuestas HTTP.
func writeError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, ErrNotFound), errors.Is(err, ErrBranchNotFound):
		httpx.NotFound(w, r)
	case errors.Is(err, ErrForbidden):
		httpx.Forbidden(w)
	case errors.Is(err, ErrInvalidInput):
		httpx.InvalidInput(w)
	default:
		httpx.InternalError(w, err)
	}
}
