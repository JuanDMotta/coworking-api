package booking

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"nidos/internal/auth"
)

// Códigos de error de PostgreSQL (SQLSTATE).
const (
	exclusionViolation = "23P01"
	deadlockDetected   = "40P01"
)

// maxAttempts limita los reintentos tras un bloqueo mutuo.
const maxAttempts = 3

// SQLRepository guarda reservas en SQLite o PostgreSQL.
type SQLRepository struct {
	db *sql.DB
}

// NewSQLRepository crea el repositorio.
func NewSQLRepository(db *sql.DB) *SQLRepository {
	return &SQLRepository{db: db}
}

// FindSpace devuelve los datos de reserva de un espacio activo.
func (r *SQLRepository) FindSpace(ctx context.Context, spaceID int64) (Space, error) {
	var space Space
	err := r.db.QueryRowContext(ctx, `SELECT s.price_per_hour, b.timezone, b.opening_hour, b.closing_hour,
			s.name, b.name, c.name, b.id
		FROM spaces s
		JOIN branches b ON b.id = s.branch_id
		JOIN coworkings c ON c.id = b.coworking_id
		WHERE s.active AND s.id = $1`, spaceID).
		Scan(&space.PricePerHour, &space.Timezone, &space.OpeningHour, &space.ClosingHour,
			&space.Name, &space.BranchName, &space.CoworkingName, &space.BranchID)
	if errors.Is(err, sql.ErrNoRows) {
		return Space{}, ErrSpaceNotFound
	}
	return space, err
}

// ListBusy devuelve las reservas activas que tocan el intervalo.
func (r *SQLRepository) ListBusy(ctx context.Context, spaceID int64, from, to time.Time) ([]Period, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT starts_at, ends_at FROM bookings
		WHERE space_id = $1 AND status = 'active' AND starts_at < $2 AND ends_at > $3
		ORDER BY starts_at`, spaceID, to.Unix(), from.Unix())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	periods := []Period{}
	for rows.Next() {
		var start, end int64
		if err := rows.Scan(&start, &end); err != nil {
			return nil, err
		}
		periods = append(periods, Period{Start: time.Unix(start, 0), End: time.Unix(end, 0)})
	}
	return periods, rows.Err()
}

// Create verifica los cruces y guarda la reserva en la misma transacción.
func (r *SQLRepository) Create(ctx context.Context, booking Booking) (Booking, error) {
	var err error
	for range maxAttempts {
		var id int64
		id, err = r.insert(ctx, booking)
		if err == nil {
			booking.ID = id
			return booking, nil
		}
		// Con inserciones simultáneas, PostgreSQL puede abortar una por bloqueo
		// mutuo en lugar de informar el cruce. Al reintentar se sabe cuál es.
		if !hasCode(err, deadlockDetected) {
			break
		}
	}
	if hasCode(err, exclusionViolation) {
		return Booking{}, ErrSlotTaken
	}
	return Booking{}, err
}

func (r *SQLRepository) insert(ctx context.Context, booking Booking) (int64, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	// Dentro de la transacción todo usa tx: SQLite solo tiene una conexión.
	var taken bool
	err = tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM bookings
		WHERE space_id = $1 AND status = 'active' AND starts_at < $2 AND ends_at > $3)`,
		booking.SpaceID, booking.EndsAt.Unix(), booking.StartsAt.Unix()).Scan(&taken)
	if err != nil {
		return 0, err
	}
	if taken {
		return 0, ErrSlotTaken
	}

	var id int64
	err = tx.QueryRowContext(ctx, `INSERT INTO bookings
		(space_id, user_id, starts_at, ends_at, status, price_per_hour, total_price, verification_code)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id`,
		booking.SpaceID, booking.UserID, booking.StartsAt.Unix(), booking.EndsAt.Unix(),
		booking.Status, booking.PricePerHour, booking.TotalPrice, booking.VerificationCode).Scan(&id)
	if err != nil {
		return 0, err
	}
	if err := insertServices(ctx, tx, id, booking.Services); err != nil {
		return 0, err
	}
	return id, tx.Commit()
}

// Una reserva se muestra aunque su espacio se haya desactivado después.
const selectBookings = `SELECT k.id, k.space_id, k.user_id, k.starts_at, k.ends_at, k.status,
		k.price_per_hour, k.total_price, k.verification_code, s.name, b.name, c.name, b.timezone, b.id,
		c.id, u.name, u.email, COALESCE(k.cancelled_by, '')
	FROM bookings k
	JOIN users u ON u.id = k.user_id
	JOIN spaces s ON s.id = k.space_id
	JOIN branches b ON b.id = s.branch_id
	JOIN coworkings c ON c.id = b.coworking_id`

// ListByUser devuelve las reservas de un usuario, las más recientes primero.
func (r *SQLRepository) ListByUser(ctx context.Context, userID int64) ([]Booking, error) {
	bookings, err := r.list(ctx, selectBookings+" WHERE k.user_id = $1 ORDER BY k.starts_at DESC, k.id DESC", userID)
	if err != nil {
		return nil, err
	}
	return bookings, r.attachServices(ctx, bookings, "WHERE k.user_id = $1", userID)
}

// list lee las reservas de una consulta, sin sus servicios. Al terminar, las
// filas ya liberaron la conexión, que SQLite necesita para la consulta siguiente.
func (r *SQLRepository) list(ctx context.Context, query string, args ...any) ([]Booking, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	bookings := []Booking{}
	for rows.Next() {
		booking, err := scanBooking(rows)
		if err != nil {
			return nil, err
		}
		bookings = append(bookings, booking)
	}
	return bookings, rows.Err()
}

// Get busca una reserva por su id.
func (r *SQLRepository) Get(ctx context.Context, id int64) (Booking, error) {
	return r.getOne(ctx, selectBookings+" WHERE k.id = $1", id)
}

// GetByCode busca una reserva por su código de verificación.
func (r *SQLRepository) GetByCode(ctx context.Context, code string) (Booking, error) {
	return r.getOne(ctx, selectBookings+" WHERE k.verification_code = $1", code)
}

// Cancel marca la reserva como cancelada, sin borrarla.
func (r *SQLRepository) Cancel(ctx context.Context, id int64, cancelledBy auth.Role) error {
	// La condición sobre el estado evita cancelar dos veces a la vez.
	result, err := r.db.ExecContext(ctx,
		"UPDATE bookings SET status = 'cancelled', cancelled_by = $1 WHERE id = $2 AND status = 'active'",
		cancelledBy, id)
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
	return nil
}

func (r *SQLRepository) getOne(ctx context.Context, query string, arg any) (Booking, error) {
	booking, err := scanBooking(r.db.QueryRowContext(ctx, query, arg))
	if errors.Is(err, sql.ErrNoRows) {
		return Booking{}, ErrNotFound
	}
	if err != nil {
		return Booking{}, err
	}
	bookings := []Booking{booking}
	err = r.attachServices(ctx, bookings, "WHERE bs.booking_id = $1", booking.ID)
	return bookings[0], err
}

// scanner lo cumplen *sql.Row y *sql.Rows.
type scanner interface {
	Scan(dest ...any) error
}

func scanBooking(row scanner) (Booking, error) {
	var b Booking
	var startsAt, endsAt int64
	err := row.Scan(&b.ID, &b.SpaceID, &b.UserID, &startsAt, &endsAt, &b.Status,
		&b.PricePerHour, &b.TotalPrice, &b.VerificationCode,
		&b.SpaceName, &b.BranchName, &b.CoworkingName, &b.Timezone, &b.BranchID,
		&b.CoworkingID, &b.MemberName, &b.MemberEmail, &b.CancelledBy)
	b.StartsAt, b.EndsAt = time.Unix(startsAt, 0), time.Unix(endsAt, 0)
	return b, err
}

// hasCode indica si err es un error de PostgreSQL con ese código.
func hasCode(err error, code string) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == code
}
