package addon

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"nidos/internal/auth"
	"nidos/internal/platform/database/dbtest"
)

func adminOf(coworkingID int64) auth.User {
	return auth.User{Role: auth.RoleAdmin, CoworkingID: &coworkingID}
}

func TestAdmin(t *testing.T) {
	service := NewService(fakeRepository{{ID: 1, BranchID: 10}}, fakeBranches{10: true})
	ctx := context.Background()
	price := int64(0)
	input := Input{Name: "Water", Description: "Free water.", Price: &price}

	for name, test := range map[string]struct {
		user    auth.User
		id      int64
		input   Input
		wantErr error
	}{
		"owner, free service": {adminOf(1), 1, input, nil},
		"other coworking":     {adminOf(2), 1, input, ErrForbidden},
		"member":              {auth.User{Role: auth.RoleMember}, 1, input, ErrForbidden},
		"unknown service":     {adminOf(1), 9, input, ErrNotFound},
		"no price":            {adminOf(1), 1, Input{Name: "a", Description: "b"}, ErrInvalidInput},
	} {
		if _, err := service.Update(ctx, test.user, test.id, test.input); !errors.Is(err, test.wantErr) {
			t.Errorf("%s: error = %v, want %v", name, err, test.wantErr)
		}
	}
}

func TestAdminListAndReactivate(t *testing.T) {
	service := NewService(fakeRepository{{ID: 2, BranchID: 10}}, fakeBranches{10: true})
	ctx := context.Background()

	for name, test := range map[string]struct {
		user    auth.User
		wantErr error
	}{
		"owner":           {adminOf(1), nil},
		"other coworking": {adminOf(2), ErrForbidden},
		"member":          {auth.User{Role: auth.RoleMember}, ErrForbidden},
	} {
		if _, err := service.ListForAdmin(ctx, test.user, 10); !errors.Is(err, test.wantErr) {
			t.Errorf("%s: ListForAdmin() error = %v, want %v", name, err, test.wantErr)
		}
		if err := service.Reactivate(ctx, test.user, 2); !errors.Is(err, test.wantErr) {
			t.Errorf("%s: Reactivate() error = %v, want %v", name, err, test.wantErr)
		}
	}
	if err := service.Reactivate(ctx, adminOf(1), 9); !errors.Is(err, ErrNotFound) {
		t.Errorf("Reactivate(unknown) error = %v", err)
	}
}

func TestSQLRepositoryAdmin(t *testing.T) {
	dbtest.Run(t, func(t *testing.T, db *sql.DB) {
		for _, query := range []string{
			"INSERT INTO coworkings (id, name) VALUES (1, 'First')",
			`INSERT INTO branches (id, coworking_id, name, address, timezone, opening_hour, closing_hour)
				VALUES (10, 1, 'Downtown', '100 Main St', 'America/Mexico_City', 8, 20)`,
		} {
			if _, err := db.Exec(query); err != nil {
				t.Fatal(err)
			}
		}
		ctx := context.Background()
		repository := NewSQLRepository(db)

		addon, err := repository.Create(ctx, Addon{BranchID: 10, Name: "A", Description: "x", Price: 100})
		if err != nil {
			t.Fatal(err)
		}
		addon.Name, addon.Price = "B", 200
		if err := repository.Update(ctx, addon); err != nil {
			t.Fatal(err)
		}
		if got, err := repository.GetActive(ctx, addon.ID); err != nil || got != addon {
			t.Errorf("GetActive() = %+v, %v, want %+v", got, err, addon)
		}
		if err := repository.Deactivate(ctx, addon.ID); err != nil {
			t.Fatal(err)
		}
		if _, err := repository.GetActive(ctx, addon.ID); !errors.Is(err, ErrNotFound) {
			t.Errorf("GetActive(inactive) error = %v", err)
		}

		want := AdminAddon{Addon: addon, Active: false}
		if all, err := repository.ListByBranch(ctx, 10); err != nil || len(all) != 1 || all[0] != want {
			t.Errorf("ListByBranch() = %+v, %v, want %+v", all, err, want)
		}
		if err := repository.Reactivate(ctx, addon.ID); err != nil {
			t.Fatal(err)
		}
		if got, err := repository.Get(ctx, addon.ID); err != nil || !got.Active {
			t.Errorf("Get() after Reactivate = %+v, %v", got, err)
		}
		if err := repository.Reactivate(ctx, addon.ID); !errors.Is(err, ErrNotFound) {
			t.Errorf("Reactivate(active) error = %v", err)
		}
	})
}
