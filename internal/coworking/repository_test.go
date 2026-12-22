package coworking

import (
	"context"
	"database/sql"
	"testing"

	"nidos/internal/platform/database/dbtest"
)

func TestSQLRepository(t *testing.T) {
	dbtest.Run(t, func(t *testing.T, db *sql.DB) {
		ctx := context.Background()
		repository := NewSQLRepository(db)

		empty, err := repository.List(ctx)
		if err != nil || empty == nil || len(empty) != 0 {
			t.Fatalf("List() on empty database = %#v, %v", empty, err)
		}

		for _, query := range []string{
			"INSERT INTO coworkings (id, name) VALUES (1, 'First'), (2, 'Second')",
			`INSERT INTO branches (id, coworking_id, name, address, timezone, opening_hour, closing_hour)
				VALUES (10, 1, 'Downtown', '100 Main St', 'America/Mexico_City', 8, 20)`,
		} {
			if _, err := db.Exec(query); err != nil {
				t.Fatal(err)
			}
		}

		coworkings, err := repository.List(ctx)
		if err != nil || len(coworkings) != 2 || coworkings[0].Name != "First" {
			t.Fatalf("List() = %+v, %v", coworkings, err)
		}

		branches, err := repository.ListBranches(ctx, 1)
		want := Branch{10, 1, "Downtown", "100 Main St", "America/Mexico_City", 8, 20}
		if err != nil || len(branches) != 1 || branches[0] != want {
			t.Fatalf("ListBranches() = %+v, %v, want %+v", branches, err, want)
		}

		for _, check := range []struct {
			name   string
			exists func(context.Context, int64) (bool, error)
			id     int64
			want   bool
		}{
			{"coworking", repository.Exists, 1, true},
			{"unknown coworking", repository.Exists, 99, false},
			{"branch", repository.BranchExists, 10, true},
			{"unknown branch", repository.BranchExists, 99, false},
		} {
			got, err := check.exists(ctx, check.id)
			if err != nil || got != check.want {
				t.Errorf("%s: exists = %v, %v, want %v", check.name, got, err, check.want)
			}
		}

		if owner, found, err := repository.BranchOwner(ctx, 10); err != nil || !found || owner != 1 {
			t.Errorf("BranchOwner() = %d, %v, %v", owner, found, err)
		}
		if _, found, err := repository.BranchOwner(ctx, 99); err != nil || found {
			t.Errorf("BranchOwner(unknown) found = %v, %v", found, err)
		}
	})
}
