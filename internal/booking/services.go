package booking

import (
	"cmp"
	"context"
	"slices"

	"nidos/internal/auth"
)

const (
	minQuantity = 1
	maxQuantity = 10
)

// priceServices comprueba los servicios pedidos y les pone precio. Los que ya
// estaban en la reserva (current) conservan el suyo.
func (s *Service) priceServices(ctx context.Context, branchID int64, requested []ServiceRequest,
	current []BookedService) ([]BookedService, error) {
	previous := map[int64]BookedService{}
	for _, service := range current {
		previous[service.ServiceID] = service
	}

	seen := map[int64]bool{}
	services := []BookedService{}
	for _, item := range requested {
		if seen[item.ServiceID] || item.Quantity < minQuantity || item.Quantity > maxQuantity {
			return nil, ErrInvalidInput
		}
		seen[item.ServiceID] = true

		info, err := s.repository.FindService(ctx, item.ServiceID)
		if err != nil {
			return nil, err
		}

		old, kept := previous[item.ServiceID]
		// Uno desactivado solo se puede mantener o reducir.
		if !info.Active && (!kept || item.Quantity > old.Quantity) {
			return nil, ErrInvalidInput
		}
		if info.BranchID != branchID {
			return nil, ErrServiceNotInBranch
		}

		price := info.Price
		if kept {
			price = old.UnitPrice
		}
		services = append(services, BookedService{
			ServiceID: item.ServiceID,
			Name:      info.Name,
			Quantity:  item.Quantity,
			UnitPrice: price,
		})
	}

	// El orden no depende del que envíe el cliente.
	slices.SortFunc(services, func(a, b BookedService) int { return cmp.Compare(a.ServiceID, b.ServiceID) })
	return services, nil
}

// totalPrice suma las horas y los servicios.
func totalPrice(pricePerHour int64, hours int, services []BookedService) int64 {
	total := pricePerHour * int64(hours)
	for _, service := range services {
		total += service.UnitPrice * int64(service.Quantity)
	}
	return total
}

// ChangeServices reemplaza los servicios de una reserva propia.
func (s *Service) ChangeServices(ctx context.Context, user auth.User, id int64,
	requested []ServiceRequest) (Booking, error) {
	booking, err := s.owned(ctx, user, id)
	if err != nil {
		return Booking{}, err
	}
	if booking.Status == StatusCancelled {
		return Booking{}, ErrAlreadyCancelled
	}
	// El plazo es el mismo que para cancelar.
	if booking.StartsAt.Sub(s.now()) < cancelNotice {
		return Booking{}, ErrChangeTooLate
	}
	// Sin la lista no se sabe qué se quiere: para quitar todo se envía [].
	if requested == nil {
		return Booking{}, ErrInvalidInput
	}

	services, err := s.priceServices(ctx, booking.BranchID, requested, booking.Services)
	if err != nil {
		return Booking{}, err
	}

	hours := int(booking.EndsAt.Sub(booking.StartsAt).Hours())
	booking.Services = services
	booking.TotalPrice = totalPrice(booking.PricePerHour, hours, services)

	if err := s.repository.ReplaceServices(ctx, booking.ID, services, booking.TotalPrice); err != nil {
		return Booking{}, err
	}
	return booking, nil
}
