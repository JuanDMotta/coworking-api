package space

import (
	"context"
	"database/sql"
	"errors"
)

const spaceColumns = `id, branch_id, name, type, description, capacity, price_per_hour,
	COALESCE(image_file, '')`

const selectSpaces = "SELECT " + spaceColumns + " FROM spaces WHERE active"

// SQLRepository lee espacios en SQLite o PostgreSQL.
type SQLRepository struct {
	db *sql.DB
}

// NewSQLRepository crea el repositorio.
func NewSQLRepository(db *sql.DB) *SQLRepository {
	return &SQLRepository{db: db}
}

// ListActiveByBranch devuelve los espacios activos de una sede ordenados por id.
func (r *SQLRepository) ListActiveByBranch(ctx context.Context, branchID int64) ([]Space, error) {
	rows, err := r.db.QueryContext(ctx, selectSpaces+" AND branch_id = $1 ORDER BY id", branchID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	spaces := []Space{}
	for rows.Next() {
		s, err := scanSpace(rows)
		if err != nil {
			return nil, err
		}
		spaces = append(spaces, s)
	}
	return spaces, rows.Err()
}

// GetActive devuelve un espacio activo o ErrNotFound.
func (r *SQLRepository) GetActive(ctx context.Context, id int64) (Space, error) {
	s, err := scanSpace(r.db.QueryRowContext(ctx, selectSpaces+" AND id = $1", id))
	if errors.Is(err, sql.ErrNoRows) {
		return Space{}, ErrNotFound
	}
	return s, err
}

// scanner lo cumplen *sql.Row y *sql.Rows.
type scanner interface {
	Scan(dest ...any) error
}

// scanSpace lee spaceColumns y, después, las columnas que se pidan en extra.
func scanSpace(row scanner, extra ...any) (Space, error) {
	var s Space
	dest := []any{&s.ID, &s.BranchID, &s.Name, &s.Type, &s.Description, &s.Capacity, &s.PricePerHour, &s.ImageFile}
	err := row.Scan(append(dest, extra...)...)
	return s, err
}
