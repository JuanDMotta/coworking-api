package booking

import (
	"context"
	"database/sql"
	"errors"
	"reflect"
	"testing"

	"nidos/internal/auth"
	"nidos/internal/platform/database/dbtest"
)

func TestSQLRepositoryServices(t *testing.T) {
	dbtest.Run(t, func(t *testing.T, db *sql.DB) {
		insertFixtures(t, db)
		if _, err := db.Exec(`INSERT INTO services (id, branch_id, name, description, price, active)
			VALUES (1, 10, 'Coffee', 'x', 200, TRUE), (2, 10, 'Old', 'x', 100, FALSE)`); err != nil {
			t.Fatal(err)
		}
		ctx := context.Background()
		repository := NewSQLRepository(db)

		info, err := repository.FindService(ctx, 2)
		if err != nil || info != (ServiceInfo{10, "Old", 100, false}) {
			t.Errorf("FindService() = %+v, %v", info, err)
		}
		if _, err := repository.FindService(ctx, 9); !errors.Is(err, ErrInvalidInput) {
			t.Errorf("FindService(unknown) error = %v, want %v", err, ErrInvalidInput)
		}

		coffee := BookedService{ServiceID: 1, Name: "Coffee", Quantity: 2, UnitPrice: 200}
		input := slot(100, 10, 1)
		input.Services = []BookedService{coffee}
		created, err := repository.Create(ctx, input)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := repository.Create(ctx, slot(100, 12, 1)); err != nil {
			t.Fatal(err)
		}

		// Cada reserva del listado recibe solo sus servicios.
		bookings, err := repository.ListByUser(ctx, 1)
		if err != nil || len(bookings) != 2 || len(bookings[0].Services) != 0 || bookings[0].Services == nil ||
			!reflect.DeepEqual(bookings[1].Services, []BookedService{coffee}) {
			t.Fatalf("ListByUser() = %+v, %v", bookings, err)
		}

		coffee.Quantity = 5
		if err := repository.ReplaceServices(ctx, created.ID, []BookedService{coffee}, 1300); err != nil {
			t.Fatal(err)
		}
		got, err := repository.Get(ctx, created.ID)
		if err != nil || got.TotalPrice != 1300 || !reflect.DeepEqual(got.Services, []BookedService{coffee}) {
			t.Errorf("Get() = %+v, %v", got, err)
		}

		if err := repository.Cancel(ctx, created.ID, auth.RoleMember); err != nil {
			t.Fatal(err)
		}
		if err := repository.ReplaceServices(ctx, created.ID, nil, 300); !errors.Is(err, ErrAlreadyCancelled) {
			t.Errorf("ReplaceServices(cancelled) error = %v, want %v", err, ErrAlreadyCancelled)
		}
	})
}
