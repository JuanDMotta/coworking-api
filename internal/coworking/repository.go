package coworking

import (
	"context"
	"database/sql"
	"errors"
)

// SQLRepository lee coworkings y sedes en SQLite o PostgreSQL.
type SQLRepository struct {
	db *sql.DB
}

// NewSQLRepository crea el repositorio.
func NewSQLRepository(db *sql.DB) *SQLRepository {
	return &SQLRepository{db: db}
}

// List devuelve los coworkings ordenados por id.
func (r *SQLRepository) List(ctx context.Context) ([]Coworking, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT id, name FROM coworkings ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// Un slice vacío se convierte en [] en JSON; uno nil, en null.
	coworkings := []Coworking{}
	for rows.Next() {
		var c Coworking
		if err := rows.Scan(&c.ID, &c.Name); err != nil {
			return nil, err
		}
		coworkings = append(coworkings, c)
	}
	return coworkings, rows.Err()
}

// Exists indica si el coworking existe.
func (r *SQLRepository) Exists(ctx context.Context, id int64) (bool, error) {
	var exists bool
	err := r.db.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM coworkings WHERE id = $1)", id).Scan(&exists)
	return exists, err
}

// BranchExists indica si la sede existe.
func (r *SQLRepository) BranchExists(ctx context.Context, id int64) (bool, error) {
	var exists bool
	err := r.db.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM branches WHERE id = $1)", id).Scan(&exists)
	return exists, err
}

// BranchOwner devuelve el coworking de una sede y si la sede existe.
func (r *SQLRepository) BranchOwner(ctx context.Context, id int64) (int64, bool, error) {
	var coworkingID int64
	err := r.db.QueryRowContext(ctx, "SELECT coworking_id FROM branches WHERE id = $1", id).Scan(&coworkingID)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	return coworkingID, err == nil, err
}

// ListBranches devuelve las sedes de un coworking ordenadas por id.
func (r *SQLRepository) ListBranches(ctx context.Context, coworkingID int64) ([]Branch, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, coworking_id, name, address, timezone, opening_hour, closing_hour
		FROM branches WHERE coworking_id = $1 ORDER BY id`, coworkingID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	branches := []Branch{}
	for rows.Next() {
		var b Branch
		err := rows.Scan(&b.ID, &b.CoworkingID, &b.Name, &b.Address, &b.Timezone, &b.OpeningHour, &b.ClosingHour)
		if err != nil {
			return nil, err
		}
		branches = append(branches, b)
	}
	return branches, rows.Err()
}
