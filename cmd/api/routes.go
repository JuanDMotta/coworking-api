package main

import (
	"database/sql"
	"net/http"
	"time"

	"nidos/internal/addon"
	"nidos/internal/auth"
	"nidos/internal/booking"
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

	addon.NewHandler(addon.NewService(addon.NewSQLRepository(db), coworkings)).Register(mux)

	authService := auth.NewService(
		auth.NewSQLRepository(db),
		auth.PasswordHasher{Iterations: auth.DefaultIterations},
		auth.NewTokens(cfg.JWTSecret, time.Now),
	)
	authHandler := auth.NewHandler(authService)
	authHandler.Register(mux)

	bookingService := booking.NewService(booking.NewSQLRepository(db), time.Now, cfg.PublicWebURL)
	booking.NewHandler(bookingService, authHandler.RequireAuth).Register(mux)

	mux.HandleFunc("/", httpx.NotFound)

	return httpx.Logger(httpx.Recover(httpx.CORS(cfg.CORSAllowedOrigin)(mux)))
}
