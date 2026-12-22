package auth

import (
	"errors"
	"net/http"

	"nidos/internal/platform/httpx"
)

// Handler atiende las rutas de registro y sesión.
type Handler struct {
	service *Service
}

// NewHandler crea el handler.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// Register añade las rutas al router.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/auth/register", h.register)
	mux.HandleFunc("POST /api/auth/login", h.login)
	mux.Handle("GET /api/me", h.RequireAuth(http.HandlerFunc(h.me)))
}

// El rol no forma parte de la petición: si llega, se ignora.
type registerRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *Handler) register(w http.ResponseWriter, r *http.Request) {
	var request registerRequest
	if !httpx.DecodeJSON(w, r, &request) {
		return
	}
	session, err := h.service.Register(r.Context(), request.Name, request.Email, request.Password)
	if err != nil {
		writeError(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, session)
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	var request loginRequest
	if !httpx.DecodeJSON(w, r, &request) {
		return
	}
	session, err := h.service.Login(r.Context(), request.Email, request.Password)
	if err != nil {
		writeError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, session)
}

func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	user, ok := UserFromContext(r.Context())
	if !ok {
		writeError(w, ErrInvalidToken)
		return
	}
	httpx.JSON(w, http.StatusOK, user)
}

// writeError traduce los errores del dominio a respuestas HTTP.
func writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrInvalidInput):
		httpx.InvalidInput(w)
	case errors.Is(err, ErrInvalidCredentials):
		httpx.Error(w, http.StatusUnauthorized, "INVALID_CREDENTIALS", "Invalid email or password")
	case errors.Is(err, ErrInvalidToken):
		httpx.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required.")
	case errors.Is(err, ErrUserBlocked):
		httpx.Error(w, http.StatusForbidden, "USER_BLOCKED", "Your account is blocked. Contact support.")
	case errors.Is(err, ErrEmailTaken):
		httpx.Error(w, http.StatusConflict, "EMAIL_TAKEN", "Email is already registered.")
	default:
		httpx.InternalError(w, err)
	}
}
