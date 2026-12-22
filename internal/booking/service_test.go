package booking

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"nidos/internal/auth"
)

// fakeRepository tiene un espacio con id 1, abierto de 8 a 20.
type fakeRepository struct{ bookings []Booking }

func (f *fakeRepository) FindSpace(_ context.Context, spaceID int64) (Space, error) {
	if spaceID != 1 {
		return Space{}, ErrSpaceNotFound
	}
	return Space{PricePerHour: 1000, Timezone: "America/Mexico_City", OpeningHour: 8, ClosingHour: 20}, nil
}

func (f *fakeRepository) ListBusy(context.Context, int64, time.Time, time.Time) ([]Period, error) {
	periods := []Period{}
	for _, b := range f.bookings {
		periods = append(periods, Period{Start: b.StartsAt, End: b.EndsAt})
	}
	return periods, nil
}

func (f *fakeRepository) Create(_ context.Context, booking Booking) (Booking, error) {
	booking.ID = int64(len(f.bookings) + 1)
	f.bookings = append(f.bookings, booking)
	return booking, nil
}

// Son las 10:30 del 10 de enero en la Ciudad de México (16:30 UTC).
func testClock() time.Time { return time.Date(2027, 1, 10, 16, 30, 0, 0, time.UTC) }

var member = auth.User{ID: 7, Role: auth.RoleMember}

func request(spaceID int64, date string, start, hours int) Request {
	return Request{SpaceID: spaceID, Date: date, StartHour: &start, Hours: hours}
}

func TestCreate(t *testing.T) {
	tests := []struct {
		name    string
		user    auth.User
		request Request
		want    error
	}{
		{"next hour", member, request(1, "2027-01-10", 11, 1), nil},
		{"until closing", member, request(1, "2027-01-11", 12, 8), nil},
		{"last day", member, request(1, "2027-02-09", 19, 1), nil},
		{"admin", auth.User{Role: auth.RoleAdmin}, request(1, "2027-01-11", 10, 1), ErrForbidden},
		{"no hours", member, request(1, "2027-01-11", 10, 0), ErrInvalidInput},
		{"nine hours", member, request(1, "2027-01-11", 8, 9), ErrInvalidInput},
		{"no start hour", member, Request{SpaceID: 1, Date: "2027-01-11", Hours: 1}, ErrInvalidInput},
		{"bad date", member, request(1, "11/01/2027", 10, 1), ErrInvalidInput},
		{"unknown space", member, request(2, "2027-01-11", 10, 1), ErrSpaceNotFound},
		{"current hour", member, request(1, "2027-01-10", 10, 1), ErrInPast},
		{"yesterday", member, request(1, "2027-01-09", 15, 1), ErrInPast},
		{"31 days ahead", member, request(1, "2027-02-10", 10, 1), ErrTooFar},
		{"before opening", member, request(1, "2027-01-11", 7, 2), ErrOutsideOpeningHours},
		{"after closing", member, request(1, "2027-01-11", 19, 2), ErrOutsideOpeningHours},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			service := NewService(&fakeRepository{}, testClock)

			_, err := service.Create(context.Background(), test.user, test.request)
			if !errors.Is(err, test.want) {
				t.Errorf("error = %v, want %v", err, test.want)
			}
		})
	}
}

func TestCreateStoresPriceAndLocalTime(t *testing.T) {
	service := NewService(&fakeRepository{}, testClock)

	booking, err := service.Create(context.Background(), member, request(1, "2027-01-11", 10, 3))
	if err != nil {
		t.Fatal(err)
	}
	if booking.UserID != 7 || booking.PricePerHour != 1000 || booking.TotalPrice != 3000 {
		t.Errorf("booking = %+v", booking)
	}
	if got := booking.StartsAt.Format(time.RFC3339); got != "2027-01-11T10:00:00-06:00" {
		t.Errorf("starts_at = %s", got)
	}
	if got := booking.EndsAt.Format(time.RFC3339); got != "2027-01-11T13:00:00-06:00" {
		t.Errorf("ends_at = %s", got)
	}
}

func TestAvailability(t *testing.T) {
	service := NewService(&fakeRepository{}, testClock)
	ctx := context.Background()
	if _, err := service.Create(ctx, member, request(1, "2027-01-10", 13, 2)); err != nil {
		t.Fatal(err)
	}

	// Comprueba qué horas salen libres en una fecha.
	free := func(date string) []int {
		t.Helper()
		slots, err := service.Availability(ctx, 1, date)
		if err != nil {
			t.Fatal(err)
		}
		if len(slots) != 12 || slots[0].Hour != 8 || slots[11].Hour != 19 {
			t.Fatalf("slots = %+v, want hours 8 to 19", slots)
		}
		hours := []int{}
		for _, slot := range slots {
			if slot.Available {
				hours = append(hours, slot.Hour)
			}
		}
		return hours
	}

	// Hoy: ya pasó hasta las 10 y las 13 y 14 están ocupadas.
	if got, want := free("2027-01-10"), []int{11, 12, 15, 16, 17, 18, 19}; !slices.Equal(got, want) {
		t.Errorf("today = %v, want %v", got, want)
	}
	for _, date := range []string{"2027-01-09", "2027-02-10"} {
		if got := free(date); len(got) != 0 {
			t.Errorf("%s = %v, want no free hours", date, got)
		}
	}
}
