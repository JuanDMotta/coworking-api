package httpx

import (
	"encoding/json"
	"net/http"
	"strconv"
)

// PathID lee el parámetro {id} de la ruta. Si no es un entero positivo,
// responde 400 y devuelve false.
func PathID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		InvalidInput(w)
		return 0, false
	}
	return id, true
}

// maxBodySize limita el cuerpo JSON de una petición a 1 MB.
const maxBodySize = 1 << 20

// DecodeJSON lee el cuerpo de la petición en target. Si no es un JSON válido,
// responde 400 y devuelve false.
func DecodeJSON(w http.ResponseWriter, r *http.Request, target any) bool {
	body := http.MaxBytesReader(w, r.Body, maxBodySize)
	if err := json.NewDecoder(body).Decode(target); err != nil {
		InvalidInput(w)
		return false
	}
	return true
}
