// Package dbtest prepara bases de datos para las pruebas.
package dbtest

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"

	"nidos/internal/platform/config"
	"nidos/internal/platform/database"
)

// Run ejecuta test en SQLite y, si TEST_DATABASE_URL está definida, también
// en PostgreSQL. Cada ejecución recibe una base vacía y ya migrada.
func Run(t *testing.T, test func(t *testing.T, db *sql.DB)) {
	t.Helper()

	t.Run(config.DriverSQLite, func(t *testing.T) {
		test(t, NewSQLite(t))
	})

	t.Run(config.DriverPostgres, func(t *testing.T) {
		rawURL := os.Getenv("TEST_DATABASE_URL")
		if rawURL == "" {
			t.Skip("TEST_DATABASE_URL is not set")
		}
		test(t, newPostgres(t, rawURL))
	})
}

// NewSQLite crea una base SQLite temporal.
func NewSQLite(t *testing.T) *sql.DB {
	t.Helper()
	return open(t, config.Config{
		DBDriver:   config.DriverSQLite,
		SQLitePath: filepath.Join(t.TempDir(), "test.db"),
	})
}

// newPostgres crea un esquema propio para la prueba y lo borra al terminar.
// Así las pruebas no se pisan entre sí ni tocan otros datos.
func newPostgres(t *testing.T, rawURL string) *sql.DB {
	t.Helper()

	cfg := config.Config{DBDriver: config.DriverPostgres, DatabaseURL: rawURL}
	admin, err := database.Open(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { admin.Close() })

	// La extensión vive en public: así no se borra con el esquema de una prueba.
	// Si otra prueba la crea a la vez puede fallar aquí; la migración lo
	// vuelve a intentar y ya la encontrará.
	_, _ = admin.Exec("CREATE EXTENSION IF NOT EXISTS btree_gist WITH SCHEMA public")

	schema := fmt.Sprintf("test_%d", time.Now().UnixNano())
	if _, err := admin.Exec("CREATE SCHEMA " + schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := admin.Exec("DROP SCHEMA " + schema + " CASCADE"); err != nil {
			t.Error(err)
		}
	})

	parsed, err := url.Parse(rawURL)
	if err != nil {
		t.Fatal(err)
	}
	query := parsed.Query()
	query.Set("search_path", schema)
	parsed.RawQuery = query.Encode()
	cfg.DatabaseURL = parsed.String()

	return open(t, cfg)
}

func open(t *testing.T, cfg config.Config) *sql.DB {
	t.Helper()

	db, err := database.Open(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	// Las limpiezas se ejecutan en orden inverso: esta va antes de borrar el esquema.
	t.Cleanup(func() { db.Close() })

	if err := database.Migrate(context.Background(), db, cfg.DBDriver); err != nil {
		t.Fatal(err)
	}
	return db
}
