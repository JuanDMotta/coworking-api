package booking

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"nidos/internal/auth"
	"nidos/internal/platform/database/dbtest"
)

func adminOf(coworkingID int64) auth.User {
	return auth.User{Role: auth.RoleAdmin, CoworkingID: &coworkingID}
}

func TestCancelAsAdmin(t *testing.T) {
	// La reserva va de 11:00 a 12:00 en la Ciudad de México (17:00 a 18:00 UTC).
	end := time.Date(2027, 1, 10, 18, 0, 0, 0, time.UTC)

	for name, test := range map[string]struct {
		now     time.Time
		user    auth.User
		id      int64
		wantErr error
	}{
		"before start":    {testClock(), adminOf(1), 1, nil},
		"in progress":     {end.Add(-time.Second), adminOf(1), 1, nil},
		"ended":           {end, adminOf(1), 1, ErrBookingEnded},
		"other coworking": {testClock(), adminOf(2), 1, ErrForbidden},
		"member":          {testClock(), member, 1, ErrForbidden},
		"unknown booking": {testClock(), adminOf(1), 9, ErrNotFound},
	} {
		t.Run(name, func(t *testing.T) {
			now := testClock()
			service := NewService(&fakeRepository{}, func() time.Time { return now }, testWebURL)
			ctx := context.Background()
			if _, err := service.Create(ctx, member, request(1, "2027-01-10", 11, 1)); err != nil {
				t.Fatal(err)
			}
			now = test.now

			booking, err := service.CancelAsAdmin(ctx, test.user, test.id)
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("error = %v, want %v", err, test.wantErr)
			}
			if err == nil && (booking.Status != StatusCancelled || booking.CancelledBy != auth.RoleAdmin) {
				t.Errorf("booking = %+v", booking)
			}
		})
	}
}

func TestListForAdmin(t *testing.T) {
	repository := &fakeRepository{}
	for range 25 {
		repository.bookings = append(repository.bookings, Booking{CoworkingID: 1, Timezone: "UTC"})
	}
	service := NewService(repository, testClock, testWebURL)
	ctx := context.Background()

	for page, want := range map[int]int{1: 20, 2: 5, 3: 0} {
		got, err := service.ListForAdmin(ctx, adminOf(1), page)
		if err != nil || len(got.Items) != want || got.Total != 25 || got.PageSize != 20 || got.Items == nil {
			t.Errorf("page %d: %d items, total %d, %v", page, len(got.Items), got.Total, err)
		}
	}
	if _, err := service.ListForAdmin(ctx, adminOf(1), 0); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("page 0 error = %v", err)
	}
	if _, err := service.ListForAdmin(ctx, member, 1); !errors.Is(err, ErrForbidden) {
		t.Errorf("member error = %v", err)
	}
}

func TestSQLRepositoryListByCoworking(t *testing.T) {
	dbtest.Run(t, func(t *testing.T, db *sql.DB) {
		insertFixtures(t, db)
		if _, err := db.Exec(`INSERT INTO services (id, branch_id, name, description, price)
			VALUES (1, 10, 'Coffee', 'x', 200)`); err != nil {
			t.Fatal(err)
		}
		ctx := context.Background()
		repository := NewSQLRepository(db)
		coffee := []BookedService{{ServiceID: 1, Name: "Coffee", Quantity: 1, UnitPrice: 200}}

		for hour := 8; hour < 11; hour++ {
			input := slot(100, hour, 1)
			input.Services = coffee
			if _, err := repository.Create(ctx, input); err != nil {
				t.Fatal(err)
			}
		}

		bookings, total, err := repository.ListByCoworking(ctx, 1, 2, 0)
		if err != nil || total != 3 || len(bookings) != 2 || bookings[0].StartsAt.UTC().Hour() != 10 {
			t.Fatalf("first page = %+v, total %d, %v", bookings, total, err)
		}
		if b := bookings[0]; b.MemberName != "Member" || b.MemberEmail != "member@nidos.test" ||
			b.CoworkingID != 1 || len(b.Services) != 1 {
			t.Errorf("booking = %+v", b)
		}
		rest, _, err := repository.ListByCoworking(ctx, 1, 2, 2)
		if err != nil || len(rest) != 1 || len(rest[0].Services) != 1 {
			t.Errorf("second page = %+v, %v", rest, err)
		}
		if none, total, err := repository.ListByCoworking(ctx, 2, 2, 0); err != nil || total != 0 || len(none) != 0 {
			t.Errorf("other coworking = %+v, total %d, %v", none, total, err)
		}
	})
}
