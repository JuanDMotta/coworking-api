package httpx

import (
	"net/http"
	"strconv"
)

// PathID lee el parámetro {id} de la ruta. Si no es un entero positivo,
// responde 400 y devuelve false.
func PathID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		Error(w, http.StatusBadRequest, "INVALID_INPUT", "Invalid input.")
		return 0, false
	}
	return id, true
}
