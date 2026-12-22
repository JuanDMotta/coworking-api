// Package health informa si la API y su base de datos responden.
package health

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"nidos/internal/platform/httpx"
)

// Pinger es lo único que se necesita de la base de datos. *sql.DB lo cumple.
type Pinger interface {
	PingContext(ctx context.Context) error
}

// Handler atiende GET /api/health.
type Handler struct {
	db     Pinger
	driver string
}

// NewHandler crea el handler de salud.
func NewHandler(db Pinger, driver string) *Handler {
	return &Handler{db: db, driver: driver}
}

type response struct {
	Status   string `json:"status"`
	Database string `json:"database"`
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Sin un plazo, una base caída podría dejar la petición colgada.
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	if err := h.db.PingContext(ctx); err != nil {
		slog.Error("database ping", "error", err)
		httpx.Error(w, http.StatusServiceUnavailable, "DATABASE_UNAVAILABLE", "Database is not available.")
		return
	}
	httpx.JSON(w, http.StatusOK, response{Status: "ok", Database: h.driver})
}
