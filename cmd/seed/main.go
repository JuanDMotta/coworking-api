// Command seed borra los datos y carga los de prueba. No usar en producción.
package main

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"os"
	"time"

	"nidos/internal/auth"
	"nidos/internal/platform/config"
	"nidos/internal/platform/database"
	"nidos/internal/platform/storage"
)

func main() {
	if err := run(); err != nil {
		slog.Error("seed failed", "error", err)
		os.Exit(1)
	}
	slog.Info("test data loaded")
}

func run() error {
	if err := config.LoadDotEnv(".env"); err != nil {
		return err
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	if !auth.ValidPassword(cfg.SeedPassword) {
		return errors.New("SEED_PASSWORD is required and must have between 8 and 20 characters")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	db, err := database.Open(ctx, cfg)
	if err != nil {
		return err
	}
	defer db.Close()

	if err := database.Migrate(ctx, db, cfg.DBDriver); err != nil {
		return err
	}
	hasher := auth.PasswordHasher{Iterations: auth.DefaultIterations}
	if err := seed(ctx, db, cfg.DBDriver, hasher, cfg.SeedPassword); err != nil {
		return err
	}
	// Las fotos se borran solo si los datos se reemplazaron bien.
	return storage.NewDisk(cfg.UploadsDir).Clear()
}

// seed reemplaza todos los datos en una sola transacción: o se cargan
// completos o la base queda como estaba.
func seed(ctx context.Context, db *sql.DB, driver string, hasher auth.PasswordHasher, password string) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if err := clear(ctx, tx, driver); err != nil {
		return err
	}

	coworkingIDs := map[string]int64{}
	for _, coworking := range coworkings {
		var coworkingID int64
		err := tx.QueryRowContext(ctx, "INSERT INTO coworkings (name) VALUES ($1) RETURNING id",
			coworking.name).Scan(&coworkingID)
		if err != nil {
			return err
		}
		coworkingIDs[coworking.name] = coworkingID

		for _, branch := range coworking.branches {
			var branchID int64
			err := tx.QueryRowContext(ctx, `INSERT INTO branches
				(coworking_id, name, address, timezone, opening_hour, closing_hour)
				VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`,
				coworkingID, branch.name, branch.address, timezone, openingHour, closingHour).Scan(&branchID)
			if err != nil {
				return err
			}

			for _, space := range spaces {
				_, err := tx.ExecContext(ctx, `INSERT INTO spaces
					(branch_id, name, type, description, capacity, price_per_hour)
					VALUES ($1, $2, $3, $4, $5, $6)`,
					branchID, space.name, space.spaceType, space.description, space.capacity, space.pricePerHour)
				if err != nil {
					return err
				}
			}

			for _, service := range services {
				_, err := tx.ExecContext(ctx, `INSERT INTO services (branch_id, name, description, price)
					VALUES ($1, $2, $3, $4)`, branchID, service.name, service.description, service.price)
				if err != nil {
					return err
				}
			}
		}
	}

	if err := seedUsers(ctx, tx, hasher, password, coworkingIDs); err != nil {
		return err
	}
	return tx.Commit()
}

// clear vacía las tablas y reinicia los id, para que las pruebas encuentren
// siempre los mismos.
func clear(ctx context.Context, tx *sql.Tx, driver string) error {
	queries := []string{"TRUNCATE booking_services, bookings, users, services, spaces, branches, coworkings RESTART IDENTITY"}
	if driver == config.DriverSQLite {
		// Primero las tablas que dependen de otras.
		queries = []string{"DELETE FROM booking_services", "DELETE FROM bookings", "DELETE FROM users",
			"DELETE FROM services", "DELETE FROM spaces", "DELETE FROM branches", "DELETE FROM coworkings"}
	}

	for _, query := range queries {
		if _, err := tx.ExecContext(ctx, query); err != nil {
			return err
		}
	}
	return nil
}
