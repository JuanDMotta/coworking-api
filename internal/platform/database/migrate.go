package database

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"path"
	"time"
)

// Las migraciones viajan dentro del binario.
//
//go:embed migrations
var migrations embed.FS

// Migrate aplica en orden las migraciones pendientes del motor indicado.
// Las aplicadas quedan registradas en la tabla schema_migrations.
func Migrate(ctx context.Context, db *sql.DB, driver string) error {
	_, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version    TEXT PRIMARY KEY,
		applied_at BIGINT NOT NULL
	)`)
	if err != nil {
		return fmt.Errorf("create schema_migrations: %w", err)
	}

	// ReadDir devuelve los archivos ordenados por nombre.
	dir := path.Join("migrations", driver)
	files, err := fs.ReadDir(migrations, dir)
	if err != nil {
		return fmt.Errorf("read migrations for %q: %w", driver, err)
	}

	for _, file := range files {
		if err := apply(ctx, db, dir, file.Name()); err != nil {
			return fmt.Errorf("migration %s: %w", file.Name(), err)
		}
	}
	return nil
}

// apply ejecuta una migración y la registra en la misma transacción.
func apply(ctx context.Context, db *sql.DB, dir, name string) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	// Rollback no hace nada si la transacción ya se confirmó.
	defer tx.Rollback()

	var count int
	err = tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM schema_migrations WHERE version = $1", name).Scan(&count)
	if err != nil || count > 0 {
		return err
	}

	script, err := migrations.ReadFile(path.Join(dir, name))
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, string(script)); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, "INSERT INTO schema_migrations (version, applied_at) VALUES ($1, $2)",
		name, time.Now().Unix())
	if err != nil {
		return err
	}
	return tx.Commit()
}
