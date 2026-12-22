package booking

import (
	"context"
	"database/sql"
	"errors"
)

const selectBookedServices = `SELECT bs.booking_id, bs.service_id, s.name, bs.quantity, bs.unit_price
	FROM booking_services bs
	JOIN services s ON s.id = bs.service_id
	JOIN bookings k ON k.id = bs.booking_id`

// FindService devuelve un servicio, esté activo o no. Si no existe, el
// pedido no es válido.
func (r *SQLRepository) FindService(ctx context.Context, id int64) (ServiceInfo, error) {
	var info ServiceInfo
	err := r.db.QueryRowContext(ctx, "SELECT branch_id, name, price, active FROM services WHERE id = $1", id).
		Scan(&info.BranchID, &info.Name, &info.Price, &info.Active)
	if errors.Is(err, sql.ErrNoRows) {
		return ServiceInfo{}, ErrInvalidInput
	}
	return info, err
}

// ReplaceServices cambia los servicios y el total de una reserva activa.
func (r *SQLRepository) ReplaceServices(ctx context.Context, bookingID int64, services []BookedService, total int64) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Actualizar primero la reserva la bloquea: dos cambios simultáneos se
	// aplican uno detrás de otro, y no se modifica una cancelada.
	result, err := tx.ExecContext(ctx,
		"UPDATE bookings SET total_price = $1 WHERE id = $2 AND status = 'active'", total, bookingID)
	if err != nil {
		return err
	}
	updated, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if updated == 0 {
		return ErrAlreadyCancelled
	}

	if _, err := tx.ExecContext(ctx, "DELETE FROM booking_services WHERE booking_id = $1", bookingID); err != nil {
		return err
	}
	if err := insertServices(ctx, tx, bookingID, services); err != nil {
		return err
	}
	return tx.Commit()
}

func insertServices(ctx context.Context, tx *sql.Tx, bookingID int64, services []BookedService) error {
	for _, service := range services {
		_, err := tx.ExecContext(ctx, `INSERT INTO booking_services (booking_id, service_id, quantity, unit_price)
			VALUES ($1, $2, $3, $4)`, bookingID, service.ServiceID, service.Quantity, service.UnitPrice)
		if err != nil {
			return err
		}
	}
	return nil
}

// attachServices rellena los servicios de las reservas que cumplen condition.
func (r *SQLRepository) attachServices(ctx context.Context, bookings []Booking, condition string, args ...any) error {
	rows, err := r.db.QueryContext(ctx, selectBookedServices+" "+condition+" ORDER BY bs.service_id", args...)
	if err != nil {
		return err
	}
	defer rows.Close()

	byBooking := map[int64][]BookedService{}
	for rows.Next() {
		var bookingID int64
		var service BookedService
		if err := rows.Scan(&bookingID, &service.ServiceID, &service.Name, &service.Quantity, &service.UnitPrice); err != nil {
			return err
		}
		byBooking[bookingID] = append(byBooking[bookingID], service)
	}
	if err := rows.Err(); err != nil {
		return err
	}

	for i := range bookings {
		// Sin servicios se envía [] y no null.
		bookings[i].Services = append([]BookedService{}, byBooking[bookings[i].ID]...)
	}
	return nil
}
