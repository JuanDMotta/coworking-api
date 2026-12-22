package booking

import (
	"context"
	"crypto/rand"
	"fmt"
	"strings"
	"time"

	"nidos/internal/auth"
)

const (
	minHours = 1
	maxHours = 8
	// maxDaysAhead es la anticipación máxima, contada por fechas.
	maxDaysAhead = 30
	// cancelNotice es la antelación mínima para cancelar.
	cancelNotice = time.Minute
)

// Repository es lo que el service necesita para leer y guardar reservas.
type Repository interface {
	// FindSpace devuelve un espacio activo o ErrSpaceNotFound.
	FindSpace(ctx context.Context, spaceID int64) (Space, error)
	// ListBusy devuelve las reservas activas que tocan el intervalo.
	ListBusy(ctx context.Context, spaceID int64, from, to time.Time) ([]Period, error)
	// Create guarda la reserva o devuelve ErrSlotTaken.
	Create(ctx context.Context, booking Booking) (Booking, error)
	// ListByUser devuelve las reservas de un usuario, las más recientes primero.
	ListByUser(ctx context.Context, userID int64) ([]Booking, error)
	// Get y GetByCode devuelven ErrNotFound si no existe.
	Get(ctx context.Context, id int64) (Booking, error)
	GetByCode(ctx context.Context, code string) (Booking, error)
	// Cancel cancela una reserva activa o devuelve ErrAlreadyCancelled.
	Cancel(ctx context.Context, id int64, cancelledBy auth.Role) error
	// ListByCoworking devuelve un tramo de las reservas y el total.
	ListByCoworking(ctx context.Context, coworkingID int64, limit, offset int) ([]Booking, int, error)
	// FindService devuelve ErrInvalidInput si el servicio no existe.
	FindService(ctx context.Context, id int64) (ServiceInfo, error)
	// ReplaceServices cambia los servicios de una reserva activa.
	ReplaceServices(ctx context.Context, bookingID int64, services []BookedService, total int64) error
}

// Service aplica las reglas de reserva.
type Service struct {
	repository Repository
	now        func() time.Time
	webURL     string
}

// NewService crea el service. now es el reloj, que las pruebas pueden fijar, y
// webURL la dirección de la web a la que apuntan los QR.
func NewService(repository Repository, now func() time.Time, webURL string) *Service {
	return &Service{repository: repository, now: now, webURL: strings.TrimRight(webURL, "/")}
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

	services, err := s.priceServices(ctx, space.BranchID, request.Services, nil)
	if err != nil {
		return Booking{}, err
	}

	return s.repository.Create(ctx, Booking{
		SpaceID:      request.SpaceID,
		UserID:       user.ID,
		StartsAt:     startsAt,
		EndsAt:       atHour(day, end),
		Status:       StatusActive,
		PricePerHour: space.PricePerHour,
		TotalPrice:   totalPrice(space.PricePerHour, request.Hours, services),
		Services:     services,
		BranchID:     space.BranchID,

		SpaceName:        space.Name,
		BranchName:       space.BranchName,
		CoworkingName:    space.CoworkingName,
		VerificationCode: rand.Text(),
		Timezone:         space.Timezone,
	})
}

// List devuelve las reservas del usuario.
func (s *Service) List(ctx context.Context, user auth.User) ([]Booking, error) {
	bookings, err := s.repository.ListByUser(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	for i := range bookings {
		if bookings[i], err = localize(bookings[i]); err != nil {
			return nil, err
		}
	}
	return bookings, nil
}

// Get devuelve el detalle de una reserva propia, con su enlace de verificación.
func (s *Service) Get(ctx context.Context, user auth.User, id int64) (Booking, error) {
	booking, err := s.owned(ctx, user, id)
	if err != nil {
		return Booking{}, err
	}
	booking.VerificationURL = s.webURL + "/verify/" + booking.VerificationCode
	return booking, nil
}

// Cancel cancela una reserva propia si todavía hay tiempo.
func (s *Service) Cancel(ctx context.Context, user auth.User, id int64) (Booking, error) {
	booking, err := s.owned(ctx, user, id)
	if err != nil {
		return Booking{}, err
	}
	if booking.Status == StatusCancelled {
		return Booking{}, ErrAlreadyCancelled
	}
	// Se permite hasta un minuto antes, incluido.
	if booking.StartsAt.Sub(s.now()) < cancelNotice {
		return Booking{}, ErrCancelTooLate
	}
	if err := s.repository.Cancel(ctx, id, auth.RoleMember); err != nil {
		return Booking{}, err
	}
	booking.Status, booking.CancelledBy = StatusCancelled, auth.RoleMember
	return booking, nil
}

// Verify devuelve los datos públicos de la reserva de un código.
func (s *Service) Verify(ctx context.Context, code string) (Verification, error) {
	booking, err := s.repository.GetByCode(ctx, code)
	if err != nil {
		return Verification{}, err
	}
	booking, err = localize(booking)
	if err != nil {
		return Verification{}, err
	}
	return Verification{
		CoworkingName: booking.CoworkingName,
		BranchName:    booking.BranchName,
		SpaceName:     booking.SpaceName,
		StartsAt:      booking.StartsAt,
		EndsAt:        booking.EndsAt,
		Status:        booking.Status,
	}, nil
}

// owned busca una reserva y comprueba que sea del usuario.
func (s *Service) owned(ctx context.Context, user auth.User, id int64) (Booking, error) {
	booking, err := s.repository.Get(ctx, id)
	if err != nil {
		return Booking{}, err
	}
	if booking.UserID != user.ID {
		return Booking{}, ErrForbidden
	}
	return localize(booking)
}

// localize pasa las fechas a la zona horaria de la sede.
func localize(booking Booking) (Booking, error) {
	location, err := time.LoadLocation(booking.Timezone)
	if err != nil {
		return Booking{}, fmt.Errorf("load timezone: %w", err)
	}
	booking.StartsAt = booking.StartsAt.In(location)
	booking.EndsAt = booking.EndsAt.In(location)
	return booking, nil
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
