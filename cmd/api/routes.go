package main

import (
	"database/sql"
	"net/http"

	"nidos/internal/coworking"
	"nidos/internal/health"
	"nidos/internal/platform/config"
	"nidos/internal/platform/httpx"
	"nidos/internal/space"
)

// newHandler conecta las piezas y devuelve el handler completo de la API.
func newHandler(db *sql.DB, cfg config.Config) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /api/health", health.NewHandler(db, cfg.DBDriver))

	coworkings := coworking.NewSQLRepository(db)
	coworking.NewHandler(coworking.NewService(coworkings)).Register(mux)
	space.NewHandler(space.NewService(space.NewSQLRepository(db), coworkings)).Register(mux)

	mux.HandleFunc("/", httpx.NotFound)

	return httpx.Logger(httpx.Recover(httpx.CORS(cfg.CORSAllowedOrigin)(mux)))
}
