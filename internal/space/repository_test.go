package space

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"nidos/internal/platform/database/dbtest"
)

func TestSQLRepository(t *testing.T) {
	dbtest.Run(t, func(t *testing.T, db *sql.DB) {
		ctx := context.Background()
		repository := NewSQLRepository(db)

		for _, query := range []string{
			"INSERT INTO coworkings (id, name) VALUES (1, 'First')",
			`INSERT INTO branches (id, coworking_id, name, address, timezone, opening_hour, closing_hour)
				VALUES (10, 1, 'Downtown', '100 Main St', 'America/Mexico_City', 8, 20)`,
			`INSERT INTO spaces (id, branch_id, name, type, description, capacity, price_per_hour, active)
				VALUES (100, 10, 'Hot desk', 'desk', 'A desk.', 1, 300, TRUE),
				       (101, 10, 'Old room', 'meeting_room', 'Closed.', 6, 1000, FALSE)`,
		} {
			if _, err := db.Exec(query); err != nil {
				t.Fatal(err)
			}
		}

		want := Space{100, 10, "Hot desk", TypeDesk, "A desk.", 1, 300, "", ""}

		spaces, err := repository.ListActiveByBranch(ctx, 10)
		if err != nil || len(spaces) != 1 || spaces[0] != want {
			t.Fatalf("ListActiveByBranch() = %+v, %v, want only %+v", spaces, err, want)
		}

		got, err := repository.GetActive(ctx, 100)
		if err != nil || got != want {
			t.Fatalf("GetActive() = %+v, %v, want %+v", got, err, want)
		}

		// Un espacio desactivado se trata como inexistente.
		if _, err := repository.GetActive(ctx, 101); !errors.Is(err, ErrNotFound) {
			t.Errorf("GetActive(inactive) error = %v, want %v", err, ErrNotFound)
		}
	})
}
