package booking

import (
	"context"
	"fmt"
	"strings"
)

// ListByCoworking devuelve un tramo de las reservas de un coworking y cuántas
// hay en total.
func (r *SQLRepository) ListByCoworking(ctx context.Context, coworkingID int64, limit, offset int) ([]Booking, int, error) {
	var total int
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM bookings k
		JOIN spaces s ON s.id = k.space_id
		JOIN branches b ON b.id = s.branch_id
		WHERE b.coworking_id = $1`, coworkingID).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	bookings, err := r.list(ctx, selectBookings+
		" WHERE b.coworking_id = $1 ORDER BY k.starts_at DESC, k.id DESC LIMIT $2 OFFSET $3",
		coworkingID, limit, offset)
	if err != nil || len(bookings) == 0 {
		return bookings, total, err
	}

	// Se piden solo los servicios de las reservas de esta página.
	ids := make([]any, len(bookings))
	placeholders := make([]string, len(bookings))
	for i, booking := range bookings {
		ids[i] = booking.ID
		placeholders[i] = fmt.Sprintf("$%d", i+1)
	}
	condition := "WHERE bs.booking_id IN (" + strings.Join(placeholders, ", ") + ")"
	return bookings, total, r.attachServices(ctx, bookings, condition, ids...)
}
