package booking

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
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
	err := r.db.QueryRowContext(ctx, `SELECT s.price_per_hour, b.timezone, b.opening_hour, b.closing_hour
		FROM spaces s JOIN branches b ON b.id = s.branch_id
		WHERE s.active AND s.id = $1`, spaceID).
		Scan(&space.PricePerHour, &space.Timezone, &space.OpeningHour, &space.ClosingHour)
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
		(space_id, user_id, starts_at, ends_at, status, price_per_hour, total_price)
		VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id`,
		booking.SpaceID, booking.UserID, booking.StartsAt.Unix(), booking.EndsAt.Unix(),
		booking.Status, booking.PricePerHour, booking.TotalPrice).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, tx.Commit()
}

// hasCode indica si err es un error de PostgreSQL con ese código.
func hasCode(err error, code string) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == code
}
