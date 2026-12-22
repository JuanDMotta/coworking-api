package booking

import (
	"context"
	"fmt"
	"time"

	"nidos/internal/auth"
)

const (
	minHours = 1
	maxHours = 8
	// maxDaysAhead es la anticipación máxima, contada por fechas.
	maxDaysAhead = 30
)

// Repository es lo que el service necesita para leer y guardar reservas.
type Repository interface {
	// FindSpace devuelve un espacio activo o ErrSpaceNotFound.
	FindSpace(ctx context.Context, spaceID int64) (Space, error)
	// ListBusy devuelve las reservas activas que tocan el intervalo.
	ListBusy(ctx context.Context, spaceID int64, from, to time.Time) ([]Period, error)
	// Create guarda la reserva o devuelve ErrSlotTaken.
	Create(ctx context.Context, booking Booking) (Booking, error)
}

// Service aplica las reglas de reserva.
type Service struct {
	repository Repository
	now        func() time.Time
}

// NewService crea el service. now es el reloj, que las pruebas pueden fijar.
func NewService(repository Repository, now func() time.Time) *Service {
	return &Service{repository: repository, now: now}
}

// Create reserva un espacio para un miembro.
func (s *Service) Create(ctx context.Context, user auth.User, request Request) (Booking, error) {
	if user.Role != auth.RoleMember {
		return Booking{}, ErrForbidden
	}
	if request.SpaceID < 1 || request.StartHour == nil || *request.StartHour < 0 || *request.StartHour > 23 ||
		request.Hours < minHours || request.Hours > maxHours {
		return Booking{}, ErrInvalidInput
	}

	space, location, day, err := s.spaceAndDay(ctx, request.SpaceID, request.Date)
	if err != nil {
		return Booking{}, err
	}

	start, end := *request.StartHour, *request.StartHour+request.Hours
	startsAt := atHour(day, start)

	now := s.now().In(location)
	if !startsAt.After(now) {
		return Booking{}, ErrInPast
	}
	if day.After(lastBookableDay(now)) {
		return Booking{}, ErrTooFar
	}
	if start < space.OpeningHour || end > space.ClosingHour {
		return Booking{}, ErrOutsideOpeningHours
	}

	return s.repository.Create(ctx, Booking{
		SpaceID:      request.SpaceID,
		UserID:       user.ID,
		StartsAt:     startsAt,
		EndsAt:       atHour(day, end),
		Status:       StatusActive,
		PricePerHour: space.PricePerHour,
		TotalPrice:   space.PricePerHour * int64(request.Hours),
	})
}

// Availability devuelve todas las horas de atención de un día y si están libres.
func (s *Service) Availability(ctx context.Context, spaceID int64, date string) ([]Slot, error) {
	space, location, day, err := s.spaceAndDay(ctx, spaceID, date)
	if err != nil {
		return nil, err
	}

	busy, err := s.repository.ListBusy(ctx, spaceID,
		atHour(day, space.OpeningHour), atHour(day, space.ClosingHour))
	if err != nil {
		return nil, err
	}

	now := s.now().In(location)
	tooFar := day.After(lastBookableDay(now))

	slots := []Slot{}
	for hour := space.OpeningHour; hour < space.ClosingHour; hour++ {
		start, end := atHour(day, hour), atHour(day, hour+1)
		available := !tooFar && start.After(now)
		for _, period := range busy {
			if period.Start.Before(end) && period.End.After(start) {
				available = false
			}
		}
		slots = append(slots, Slot{Hour: hour, Available: available})
	}
	return slots, nil
}

// spaceAndDay busca el espacio y lee la fecha en la zona horaria de su sede.
func (s *Service) spaceAndDay(ctx context.Context, spaceID int64, date string) (Space, *time.Location, time.Time, error) {
	space, err := s.repository.FindSpace(ctx, spaceID)
	if err != nil {
		return Space{}, nil, time.Time{}, err
	}
	location, err := time.LoadLocation(space.Timezone)
	if err != nil {
		return Space{}, nil, time.Time{}, fmt.Errorf("load timezone: %w", err)
	}
	day, err := time.ParseInLocation(time.DateOnly, date, location)
	if err != nil {
		return Space{}, nil, time.Time{}, ErrInvalidInput
	}
	return space, location, day, nil
}

// atHour devuelve la hora en punto del día. La hora 24 es la medianoche siguiente.
func atHour(day time.Time, hour int) time.Time {
	return time.Date(day.Year(), day.Month(), day.Day(), hour, 0, 0, 0, day.Location())
}

// lastBookableDay es el último día que admite reservas.
func lastBookableDay(now time.Time) time.Time {
	return time.Date(now.Year(), now.Month(), now.Day()+maxDaysAhead, 0, 0, 0, 0, now.Location())
}
