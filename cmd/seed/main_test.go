package main

import (
	"context"
	"database/sql"
	"testing"

	"nidos/internal/platform/config"
	"nidos/internal/platform/database/dbtest"
)

func TestSeedTwiceLeavesSameData(t *testing.T) {
	dbtest.Run(t, func(t *testing.T, db *sql.DB) {
		// El nombre de la subprueba es el motor: sqlite o postgres.
		driver := config.DriverSQLite
		if t.Name() == "TestSeedTwiceLeavesSameData/postgres" {
			driver = config.DriverPostgres
		}

		for range 2 {
			if err := seed(context.Background(), db, driver); err != nil {
				t.Fatalf("seed() error = %v", err)
			}
		}

		for table, want := range map[string]int{"coworkings": 3, "branches": 6, "spaces": 18} {
			var count, maxID int
			if err := db.QueryRow("SELECT COUNT(*), MAX(id) FROM "+table).Scan(&count, &maxID); err != nil {
				t.Fatal(err)
			}
			if count != want || maxID != want {
				t.Errorf("%s: count = %d, max id = %d, want %d", table, count, maxID, want)
			}
		}
	})
}
