// Package database abre la conexión con SQLite o PostgreSQL.
package database

import (
	"context"
	"database/sql"
	"fmt"

	_ "github.com/jackc/pgx/v5/stdlib" // registra el driver "pgx"
	_ "modernc.org/sqlite"             // registra el driver "sqlite"

	"nidos/internal/platform/config"
)

// Open abre la base de datos configurada y comprueba que responde.
func Open(ctx context.Context, cfg config.Config) (*sql.DB, error) {
	driver, dsn := "pgx", cfg.DatabaseURL
	if cfg.DBDriver == config.DriverSQLite {
		// Las llaves foráneas vienen desactivadas en SQLite. El tiempo de espera
		// evita errores si otro proceso, como el seed, está escribiendo.
		driver, dsn = "sqlite", "file:"+cfg.SQLitePath+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)"
	}

	db, err := sql.Open(driver, dsn)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", cfg.DBDriver, err)
	}

	// SQLite admite un solo escritor, así que se usa una sola conexión.
	if cfg.DBDriver == config.DriverSQLite {
		db.SetMaxOpenConns(1)
	}

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("connect to %s: %w", cfg.DBDriver, err)
	}
	return db, nil
}
