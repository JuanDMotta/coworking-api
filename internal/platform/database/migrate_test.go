package database_test

import (
	"context"
	"database/sql"
	"testing"

	"nidos/internal/platform/config"
	"nidos/internal/platform/database"
	"nidos/internal/platform/database/dbtest"
)

func TestMigrateTwice(t *testing.T) {
	db := dbtest.NewSQLite(t)

	// La segunda vez no debe repetir nada.
	if err := database.Migrate(context.Background(), db, config.DriverSQLite); err != nil {
		t.Fatalf("Migrate() error = %v", err)
	}
}

func TestMigrateConstraints(t *testing.T) {
	dbtest.Run(t, func(t *testing.T, db *sql.DB) {
		// Una sede no puede apuntar a un coworking que no existe.
		_, err := db.Exec(`INSERT INTO branches
			(coworking_id, name, address, timezone, opening_hour, closing_hour)
			VALUES (999, 'x', 'x', 'America/Mexico_City', 8, 20)`)
		if err == nil {
			t.Error("insert with unknown coworking: error = nil, want an error")
		}
	})
}
