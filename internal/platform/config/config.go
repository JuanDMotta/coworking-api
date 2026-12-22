// Package config lee y valida las variables de entorno.
package config

import (
	"fmt"
	"os"
	"strconv"
)

const (
	DriverSQLite   = "sqlite"
	DriverPostgres = "postgres"
)

// Config reúne la configuración de la API.
type Config struct {
	HTTPPort          string
	DBDriver          string
	SQLitePath        string
	DatabaseURL       string
	CORSAllowedOrigin string
	// PublicWebURL es la dirección de la web a la que apuntan los QR.
	PublicWebURL string
	// UploadsDir es la carpeta donde se guardan las fotos.
	UploadsDir string
	// JWTSecret solo lo necesita la API, y SeedPassword solo el seed.
	JWTSecret    string
	SeedPassword string
}

// minSecretLength es el largo mínimo del secreto de los tokens.
const minSecretLength = 32

// ValidateJWTSecret comprueba que la API puede firmar tokens.
func (c Config) ValidateJWTSecret() error {
	if len(c.JWTSecret) < minSecretLength {
		return fmt.Errorf("JWT_SECRET is required and must have at least %d characters", minSecretLength)
	}
	return nil
}

// Load construye la configuración a partir del entorno y la valida.
func Load() (Config, error) {
	cfg := Config{
		HTTPPort:          getEnv("HTTP_PORT", "8080"),
		DBDriver:          getEnv("DB_DRIVER", DriverSQLite),
		SQLitePath:        getEnv("SQLITE_PATH", "nidos.db"),
		DatabaseURL:       os.Getenv("DATABASE_URL"),
		CORSAllowedOrigin: getEnv("CORS_ALLOWED_ORIGIN", "http://localhost:5173"),
		PublicWebURL:      getEnv("PUBLIC_WEB_URL", "http://localhost:5173"),
		UploadsDir:        getEnv("UPLOADS_DIR", "uploads"),
		JWTSecret:         os.Getenv("JWT_SECRET"),
		SeedPassword:      os.Getenv("SEED_PASSWORD"),
	}

	port, err := strconv.Atoi(cfg.HTTPPort)
	if err != nil || port < 1 || port > 65535 {
		return Config{}, fmt.Errorf("invalid HTTP_PORT %q", cfg.HTTPPort)
	}

	switch cfg.DBDriver {
	case DriverSQLite:
	case DriverPostgres:
		if cfg.DatabaseURL == "" {
			return Config{}, fmt.Errorf("DATABASE_URL is required when DB_DRIVER is %q", DriverPostgres)
		}
	default:
		return Config{}, fmt.Errorf("invalid DB_DRIVER %q: use %q or %q", cfg.DBDriver, DriverSQLite, DriverPostgres)
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
