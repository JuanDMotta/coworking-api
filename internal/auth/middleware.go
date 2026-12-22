package auth

import (
	"context"
	"net/http"
	"strings"
)

// contextKey es un tipo propio para que otros paquetes no pisen la clave.
type contextKey struct{}

// RequireAuth deja pasar solo las peticiones con un token válido de un usuario
// activo, y lo guarda en el contexto.
func (h *Handler) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		scheme, token, found := strings.Cut(r.Header.Get("Authorization"), " ")
		if !found || !strings.EqualFold(scheme, "Bearer") {
			writeError(w, ErrInvalidToken)
			return
		}

		user, err := h.service.Authenticate(r.Context(), token)
		if err != nil {
			writeError(w, err)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), contextKey{}, user)))
	})
}

// UserFromContext devuelve el usuario que dejó RequireAuth.
func UserFromContext(ctx context.Context) (User, bool) {
	user, ok := ctx.Value(contextKey{}).(User)
	return user, ok
}
