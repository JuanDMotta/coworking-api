package booking

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"nidos/internal/auth"
)

// Los servicios 1 y 2 son de la sede del espacio, el 3 de otra y el 4 está
// desactivado.
func testServices() map[int64]ServiceInfo {
	return map[int64]ServiceInfo{
		1: {BranchID: 10, Name: "Coffee", Price: 200, Active: true},
		2: {BranchID: 10, Name: "Parking", Price: 800, Active: true},
		3: {BranchID: 11, Name: "Locker", Price: 500, Active: true},
		4: {BranchID: 10, Name: "Old", Price: 100, Active: false},
	}
}

func TestCreateWithServices(t *testing.T) {
	tests := []struct {
		name      string
		services  []ServiceRequest
		wantTotal int64
		wantErr   error
	}{
		{"none", nil, 1000, nil},
		{"two services", []ServiceRequest{{2, 1}, {1, 3}}, 1000 + 800 + 600, nil},
		{"ten units", []ServiceRequest{{1, 10}}, 3000, nil},
		{"zero units", []ServiceRequest{{1, 0}}, 0, ErrInvalidInput},
		{"eleven units", []ServiceRequest{{1, 11}}, 0, ErrInvalidInput},
		{"repeated", []ServiceRequest{{1, 1}, {1, 1}}, 0, ErrInvalidInput},
		{"unknown", []ServiceRequest{{9, 1}}, 0, ErrInvalidInput},
		{"inactive", []ServiceRequest{{4, 1}}, 0, ErrInvalidInput},
		{"other branch", []ServiceRequest{{3, 1}}, 0, ErrServiceNotInBranch},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			service := NewService(&fakeRepository{services: testServices()}, testClock, testWebURL)
			input := request(1, "2027-01-11", 10, 1)
			input.Services = test.services

			booking, err := service.Create(context.Background(), member, input)
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("error = %v, want %v", err, test.wantErr)
			}
			if err == nil && (booking.TotalPrice != test.wantTotal || booking.Services == nil) {
				t.Errorf("total = %d, services = %#v, want total %d", booking.TotalPrice, booking.Services, test.wantTotal)
			}
		})
	}
}

func TestChangeServices(t *testing.T) {
	repository := &fakeRepository{services: testServices()}
	now := testClock()
	service := NewService(repository, func() time.Time { return now }, testWebURL)
	ctx := context.Background()

	// La reserva se crea con 2 cafés a 200; después el café sube y se desactiva.
	input := request(1, "2027-01-11", 10, 2)
	input.Services = []ServiceRequest{{1, 2}}
	if _, err := service.Create(ctx, member, input); err != nil {
		t.Fatal(err)
	}
	repository.services[1] = ServiceInfo{BranchID: 10, Name: "Coffee", Price: 999, Active: false}

	change := func(services []ServiceRequest, wantErr error) Booking {
		t.Helper()
		booking, err := service.ChangeServices(ctx, member, 1, services)
		if !errors.Is(err, wantErr) {
			t.Fatalf("ChangeServices(%v) error = %v, want %v", services, err, wantErr)
		}
		return booking
	}

	change([]ServiceRequest{{1, 3}}, ErrInvalidInput)
	change(nil, ErrInvalidInput)
	change([]ServiceRequest{{3, 1}}, ErrServiceNotInBranch)

	// El café conserva su precio; el parqueadero usa el actual.
	booking := change([]ServiceRequest{{2, 1}, {1, 1}}, nil)
	want := []BookedService{{1, "Coffee", 1, 200}, {2, "Parking", 1, 800}}
	if !reflect.DeepEqual(booking.Services, want) || booking.TotalPrice != 2000+200+800 {
		t.Errorf("booking = %+v", booking)
	}

	if booking := change([]ServiceRequest{}, nil); booking.TotalPrice != 2000 || len(booking.Services) != 0 {
		t.Errorf("after removing all = %+v", booking)
	}
	// Al quitarlo ya no se puede recuperar.
	change([]ServiceRequest{{1, 1}}, ErrInvalidInput)

	if _, err := service.ChangeServices(ctx, auth.User{ID: 8}, 1, []ServiceRequest{}); !errors.Is(err, ErrForbidden) {
		t.Errorf("foreign booking error = %v, want %v", err, ErrForbidden)
	}

	now = time.Date(2027, 1, 11, 15, 59, 1, 0, time.UTC) // 59 segundos antes
	change([]ServiceRequest{}, ErrChangeTooLate)

	now = testClock()
	if _, err := service.Cancel(ctx, member, 1); err != nil {
		t.Fatal(err)
	}
	change([]ServiceRequest{}, ErrAlreadyCancelled)
}
