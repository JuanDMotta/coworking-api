package booking

import (
	"context"

	"nidos/internal/auth"
)

// pageSize es el número de reservas por página del listado del admin.
const pageSize = 20

// AdminBooking es una reserva vista por el admin, con los datos del miembro.
type AdminBooking struct {
	Booking
	MemberName  string `json:"member_name"`
	MemberEmail string `json:"member_email"`
}

// Page es una página del listado del admin.
type Page struct {
	Items    []AdminBooking `json:"items"`
	Page     int            `json:"page"`
	PageSize int            `json:"page_size"`
	Total    int            `json:"total"`
}

func adminView(booking Booking) AdminBooking {
	return AdminBooking{Booking: booking, MemberName: booking.MemberName, MemberEmail: booking.MemberEmail}
}

// ListForAdmin devuelve una página de las reservas del coworking del admin.
func (s *Service) ListForAdmin(ctx context.Context, user auth.User, page int) (Page, error) {
	if user.Role != auth.RoleAdmin || user.CoworkingID == nil {
		return Page{}, ErrForbidden
	}
	if page < 1 {
		return Page{}, ErrInvalidInput
	}

	bookings, total, err := s.repository.ListByCoworking(ctx, *user.CoworkingID, pageSize, (page-1)*pageSize)
	if err != nil {
		return Page{}, err
	}

	items := []AdminBooking{}
	for _, booking := range bookings {
		booking, err = localize(booking)
		if err != nil {
			return Page{}, err
		}
		items = append(items, adminView(booking))
	}
	return Page{Items: items, Page: page, PageSize: pageSize, Total: total}, nil
}

// CancelAsAdmin cancela una reserva del coworking del admin, incluso una en
// curso, mientras no haya terminado.
func (s *Service) CancelAsAdmin(ctx context.Context, user auth.User, id int64) (AdminBooking, error) {
	if user.Role != auth.RoleAdmin {
		return AdminBooking{}, ErrForbidden
	}
	booking, err := s.repository.Get(ctx, id)
	if err != nil {
		return AdminBooking{}, err
	}
	if !user.Manages(booking.CoworkingID) {
		return AdminBooking{}, ErrForbidden
	}
	if booking.Status == StatusCancelled {
		return AdminBooking{}, ErrAlreadyCancelled
	}
	if !booking.EndsAt.After(s.now()) {
		return AdminBooking{}, ErrBookingEnded
	}

	if err := s.repository.Cancel(ctx, id, auth.RoleAdmin); err != nil {
		return AdminBooking{}, err
	}
	booking.Status, booking.CancelledBy = StatusCancelled, auth.RoleAdmin

	booking, err = localize(booking)
	if err != nil {
		return AdminBooking{}, err
	}
	return adminView(booking), nil
}
