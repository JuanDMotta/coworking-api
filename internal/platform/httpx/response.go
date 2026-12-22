// Package httpx reúne las respuestas JSON, los errores y el middleware.
package httpx

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

// ErrorBody es el formato común de todos los errores de la API.
type ErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// JSON escribe body como respuesta JSON con el código indicado.
func JSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		// Las cabeceras ya se enviaron: solo queda registrar el fallo.
		slog.Error("encode response", "error", err)
	}
}

// Error escribe un error con el formato común.
func Error(w http.ResponseWriter, status int, code, message string) {
	JSON(w, status, ErrorBody{Code: code, Message: message})
}

// InvalidInput responde a una petición con datos no válidos.
func InvalidInput(w http.ResponseWriter) {
	Error(w, http.StatusBadRequest, "INVALID_INPUT", "Invalid input.")
}

// Forbidden responde a quien no tiene permiso.
func Forbidden(w http.ResponseWriter) {
	Error(w, http.StatusForbidden, "FORBIDDEN", "You do not have permission to do this.")
}

// NotFound responde a las rutas que no existen.
func NotFound(w http.ResponseWriter, _ *http.Request) {
	Error(w, http.StatusNotFound, "NOT_FOUND", "Resource not found.")
}

// InternalError registra la causa y responde 500 sin revelar detalles.
func InternalError(w http.ResponseWriter, err error) {
	slog.Error("internal error", "error", err)
	Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Something went wrong.")
}
