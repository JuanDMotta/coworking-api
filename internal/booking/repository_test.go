package booking

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"nidos/internal/auth"
	"nidos/internal/platform/database/dbtest"
)

// insertFixtures crea un usuario y dos espacios activos (100 y 101) y uno
// desactivado (102).
func insertFixtures(t *testing.T, db *sql.DB) {
	t.Helper()
	for _, query := range []string{
		"INSERT INTO coworkings (id, name) VALUES (1, 'First')",
		`INSERT INTO branches (id, coworking_id, name, address, timezone, opening_hour, closing_hour)
			VALUES (10, 1, 'Downtown', '100 Main St', 'America/Mexico_City', 8, 20)`,
		`INSERT INTO spaces (id, branch_id, name, type, description, capacity, price_per_hour, active)
			VALUES (100, 10, 'A', 'desk', 'x', 1, 300, TRUE),
			       (101, 10, 'B', 'desk', 'x', 1, 300, TRUE),
			       (102, 10, 'C', 'desk', 'x', 1, 300, FALSE)`,
		`INSERT INTO users (id, name, email, password_hash, role)
			VALUES (1, 'Member', 'member@nidos.test', 'h', 'member')`,
	} {
		if _, err := db.Exec(query); err != nil {
			t.Fatal(err)
		}
	}
}

// slot crea una reserva que empieza a la hora indicada de un día fijo.
func slot(spaceID int64, startHour, hours int) Booking {
	start := time.Date(2027, 1, 11, startHour, 0, 0, 0, time.UTC)
	return Booking{
		SpaceID:      spaceID,
		UserID:       1,
		StartsAt:     start,
		EndsAt:       start.Add(time.Duration(hours) * time.Hour),
		Status:       StatusActive,
		PricePerHour: 300,
		TotalPrice:   300 * int64(hours),

		VerificationCode: rand.Text(),
	}
}

func TestSQLRepository(t *testing.T) {
	dbtest.Run(t, func(t *testing.T, db *sql.DB) {
		insertFixtures(t, db)
		ctx := context.Background()
		repository := NewSQLRepository(db)

		space, err := repository.FindSpace(ctx, 100)
		if err != nil || space != (Space{10, 300, "America/Mexico_City", 8, 20, "A", "Downtown", "First"}) {
			t.Fatalf("FindSpace() = %+v, %v", space, err)
		}
		if _, err := repository.FindSpace(ctx, 102); !errors.Is(err, ErrSpaceNotFound) {
			t.Errorf("FindSpace(inactive) error = %v, want %v", err, ErrSpaceNotFound)
		}

		// Los casos se ejecutan en orden sobre la misma reserva de 10 a 12.
		for _, test := range []struct {
			name    string
			booking Booking
			want    error
		}{
			{"first", slot(100, 10, 2), nil},
			{"same hours", slot(100, 10, 2), ErrSlotTaken},
			{"overlaps the start", slot(100, 9, 2), ErrSlotTaken},
			{"inside", slot(100, 11, 1), ErrSlotTaken},
			{"ends when it starts", slot(100, 8, 2), nil},
			{"starts when it ends", slot(100, 12, 1), nil},
			{"other space", slot(101, 10, 2), nil},
		} {
			if _, err := repository.Create(ctx, test.booking); !errors.Is(err, test.want) {
				t.Errorf("%s: error = %v, want %v", test.name, err, test.want)
			}
		}

		busy, err := repository.ListBusy(ctx, 100, slot(100, 10, 2).StartsAt, slot(100, 10, 2).EndsAt)
		if err != nil || len(busy) != 1 {
			t.Fatalf("ListBusy() = %+v, %v, want one period", busy, err)
		}

		// En PostgreSQL la base rechaza el cruce aunque no pase por Create.
		if strings.HasSuffix(t.Name(), "postgres") {
			_, err := db.Exec(`INSERT INTO bookings
				(space_id, user_id, starts_at, ends_at, price_per_hour, total_price)
				VALUES (100, 1, $1, $2, 300, 300)`, busy[0].Start.Unix(), busy[0].End.Unix())
			if !hasCode(err, exclusionViolation) {
				t.Errorf("direct overlapping insert: error = %v, want an exclusion violation", err)
			}
		}

		// Una reserva cancelada deja libre el horario.
		if _, err := db.Exec("UPDATE bookings SET status = 'cancelled'"); err != nil {
			t.Fatal(err)
		}
		if _, err := repository.Create(ctx, slot(100, 10, 2)); err != nil {
			t.Errorf("after cancelling: error = %v", err)
		}
	})
}

func TestSQLRepositoryConcurrentCreate(t *testing.T) {
	dbtest.Run(t, func(t *testing.T, db *sql.DB) {
		insertFixtures(t, db)
		repository := NewSQLRepository(db)

		const attempts = 10
		results := make(chan error, attempts)
		start := make(chan struct{})
		var group sync.WaitGroup
		for range attempts {
			group.Go(func() {
				// Todas esperan la señal para competir a la vez.
				<-start
				_, err := repository.Create(context.Background(), slot(100, 10, 2))
				results <- err
			})
		}
		close(start)
		group.Wait()
		close(results)

		created := 0
		for err := range results {
			switch {
			case err == nil:
				created++
			case !errors.Is(err, ErrSlotTaken):
				t.Errorf("error = %v, want %v", err, ErrSlotTaken)
			}
		}
		if created != 1 {
			t.Errorf("created = %d, want 1", created)
		}
	})
}

func TestSQLRepositoryReadAndCancel(t *testing.T) {
	dbtest.Run(t, func(t *testing.T, db *sql.DB) {
		insertFixtures(t, db)
		ctx := context.Background()
		repository := NewSQLRepository(db)

		early, err := repository.Create(ctx, slot(100, 8, 1))
		if err != nil {
			t.Fatal(err)
		}
		late, err := repository.Create(ctx, slot(100, 15, 1))
		if err != nil {
			t.Fatal(err)
		}

		bookings, err := repository.ListByUser(ctx, 1)
		if err != nil || len(bookings) != 2 || bookings[0].ID != late.ID {
			t.Fatalf("ListByUser() = %+v, %v, want the latest first", bookings, err)
		}
		if others, err := repository.ListByUser(ctx, 99); err != nil || others == nil || len(others) != 0 {
			t.Errorf("ListByUser(other) = %#v, %v", others, err)
		}

		got, err := repository.GetByCode(ctx, early.VerificationCode)
		if err != nil || got.ID != early.ID || got.UserID != 1 || got.CoworkingName != "First" ||
			got.BranchName != "Downtown" || got.SpaceName != "A" || !got.StartsAt.Equal(early.StartsAt) {
			t.Errorf("GetByCode() = %+v, %v", got, err)
		}
		if _, err := repository.Get(ctx, 999); !errors.Is(err, ErrNotFound) {
			t.Errorf("Get(unknown) error = %v, want %v", err, ErrNotFound)
		}

		if err := repository.Cancel(ctx, early.ID, auth.RoleMember); err != nil {
			t.Fatal(err)
		}
		if err := repository.Cancel(ctx, early.ID, auth.RoleAdmin); !errors.Is(err, ErrAlreadyCancelled) {
			t.Errorf("second Cancel() error = %v, want %v", err, ErrAlreadyCancelled)
		}
		if got, err := repository.Get(ctx, early.ID); err != nil || got.Status != StatusCancelled || got.CancelledBy != auth.RoleMember {
			t.Errorf("Get() = %+v, %v, want cancelled", got, err)
		}
	})
}
