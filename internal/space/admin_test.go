package space

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"

	"nidos/internal/auth"
	"nidos/internal/platform/database/dbtest"
)

func adminOf(coworkingID int64) auth.User {
	return auth.User{Role: auth.RoleAdmin, CoworkingID: &coworkingID}
}

func validInput() Input {
	capacity, price := 4, int64(900)
	return Input{Name: " Room ", Type: TypeMeetingRoom, Description: "A room.", Capacity: &capacity, PricePerHour: &price}
}

func TestAdminPermissions(t *testing.T) {
	service := NewService(fakeRepository{spaces: []Space{{ID: 1, BranchID: 10}}}, fakeBranches{10: true}, nil)
	ctx := context.Background()

	for name, test := range map[string]struct {
		user    auth.User
		id      int64
		wantErr error
	}{
		"owner":           {adminOf(1), 1, nil},
		"other coworking": {adminOf(2), 1, ErrForbidden},
		"member":          {auth.User{Role: auth.RoleMember}, 1, ErrForbidden},
		"unknown space":   {adminOf(1), 9, ErrNotFound},
	} {
		if _, err := service.Update(ctx, test.user, test.id, validInput()); !errors.Is(err, test.wantErr) {
			t.Errorf("%s: Update() error = %v, want %v", name, err, test.wantErr)
		}
		if err := service.Deactivate(ctx, test.user, test.id); !errors.Is(err, test.wantErr) {
			t.Errorf("%s: Deactivate() error = %v, want %v", name, err, test.wantErr)
		}
	}

	if _, err := service.Create(ctx, adminOf(2), 10, validInput()); !errors.Is(err, ErrForbidden) {
		t.Errorf("Create() in another coworking error = %v", err)
	}
	if _, err := service.Create(ctx, adminOf(1), 99, validInput()); !errors.Is(err, ErrNotFound) {
		t.Errorf("Create() in unknown branch error = %v", err)
	}
}

func TestAdminValidation(t *testing.T) {
	service := NewService(fakeRepository{}, fakeBranches{10: true}, nil)

	created, err := service.Create(context.Background(), adminOf(1), 10, validInput())
	if err != nil || created.Name != "Room" || created.BranchID != 10 {
		t.Fatalf("Create() = %+v, %v", created, err)
	}

	for name, change := range map[string]func(*Input){
		"empty name":       func(in *Input) { in.Name = "  " },
		"long name":        func(in *Input) { in.Name = strings.Repeat("a", 51) },
		"long description": func(in *Input) { in.Description = strings.Repeat("a", 501) },
		"unknown type":     func(in *Input) { in.Type = "garage" },
		"no capacity":      func(in *Input) { in.Capacity = nil },
		"capacity 101":     func(in *Input) { *in.Capacity = 101 },
		"no price":         func(in *Input) { in.PricePerHour = nil },
		"negative price":   func(in *Input) { *in.PricePerHour = -1 },
		"price too high":   func(in *Input) { *in.PricePerHour = 100_001 },
	} {
		input := validInput()
		change(&input)
		if _, err := service.Create(context.Background(), adminOf(1), 10, input); !errors.Is(err, ErrInvalidInput) {
			t.Errorf("%s: error = %v, want %v", name, err, ErrInvalidInput)
		}
	}
}

func TestAdminListAndReactivate(t *testing.T) {
	repository := fakeRepository{spaces: []Space{
		{ID: 1, BranchID: 10, ImageFile: "a.jpg"},
		{ID: 2, BranchID: 10, ImageFile: "b.jpg"},
	}}
	service := NewService(repository, fakeBranches{10: true}, nil)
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

	// Solo el espacio activo anuncia su foto.
	all, err := service.ListForAdmin(ctx, adminOf(1), 10)
	if err != nil || len(all) != 2 || all[0].ImageURL == "" || all[1].ImageURL != "" {
		t.Errorf("ListForAdmin() = %+v, %v", all, err)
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

		space, err := repository.Create(ctx, Space{BranchID: 10, Name: "A", Type: TypeDesk, Description: "x", Capacity: 1, PricePerHour: 100})
		if err != nil {
			t.Fatal(err)
		}
		space.Name, space.PricePerHour = "B", 200
		if err := repository.Update(ctx, space); err != nil {
			t.Fatal(err)
		}
		if got, err := repository.GetActive(ctx, space.ID); err != nil || got != space {
			t.Errorf("GetActive() = %+v, %v, want %+v", got, err, space)
		}

		if err := repository.Deactivate(ctx, space.ID); err != nil {
			t.Fatal(err)
		}
		if err := repository.Deactivate(ctx, space.ID); !errors.Is(err, ErrNotFound) {
			t.Errorf("second Deactivate() error = %v", err)
		}
		if err := repository.Update(ctx, space); !errors.Is(err, ErrNotFound) {
			t.Errorf("Update(inactive) error = %v", err)
		}

		want := AdminSpace{Space: space, Active: false}
		if all, err := repository.ListByBranch(ctx, 10); err != nil || len(all) != 1 || all[0] != want {
			t.Errorf("ListByBranch() = %+v, %v, want %+v", all, err, want)
		}
		if err := repository.Reactivate(ctx, space.ID); err != nil {
			t.Fatal(err)
		}
		if got, err := repository.Get(ctx, space.ID); err != nil || !got.Active {
			t.Errorf("Get() after Reactivate = %+v, %v", got, err)
		}
		if err := repository.Reactivate(ctx, space.ID); !errors.Is(err, ErrNotFound) {
			t.Errorf("Reactivate(active) error = %v", err)
		}
	})
}
