package addon

import (
	"context"
	"database/sql"
	"testing"

	"nidos/internal/platform/database/dbtest"
)

func TestSQLRepository(t *testing.T) {
	dbtest.Run(t, func(t *testing.T, db *sql.DB) {
		for _, query := range []string{
			"INSERT INTO coworkings (id, name) VALUES (1, 'First')",
			`INSERT INTO branches (id, coworking_id, name, address, timezone, opening_hour, closing_hour)
				VALUES (10, 1, 'Downtown', '100 Main St', 'America/Mexico_City', 8, 20)`,
			`INSERT INTO services (id, branch_id, name, description, price, active)
				VALUES (1, 10, 'Coffee', 'A cup.', 200, TRUE), (2, 10, 'Old', 'Gone.', 100, FALSE)`,
		} {
			if _, err := db.Exec(query); err != nil {
				t.Fatal(err)
			}
		}

		addons, err := NewSQLRepository(db).ListActiveByBranch(context.Background(), 10)
		want := Addon{1, 10, "Coffee", "A cup.", 200}
		if err != nil || len(addons) != 1 || addons[0] != want {
			t.Errorf("ListActiveByBranch() = %+v, %v, want only %+v", addons, err, want)
		}
	})
}
