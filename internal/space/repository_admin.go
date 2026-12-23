package space

import (
	"context"
	"database/sql"
	"errors"
)

// Create guarda el espacio y lo devuelve con su id.
func (r *SQLRepository) Create(ctx context.Context, space Space) (Space, error) {
	err := r.db.QueryRowContext(ctx, `INSERT INTO spaces
		(branch_id, name, type, description, capacity, price_per_hour)
		VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`,
		space.BranchID, space.Name, space.Type, space.Description, space.Capacity, space.PricePerHour).
		Scan(&space.ID)
	return space, err
}

// Update reemplaza los datos de un espacio activo.
func (r *SQLRepository) Update(ctx context.Context, space Space) error {
	return r.changeActive(ctx, `UPDATE spaces
		SET name = $1, type = $2, description = $3, capacity = $4, price_per_hour = $5
		WHERE id = $6 AND active`,
		space.Name, space.Type, space.Description, space.Capacity, space.PricePerHour, space.ID)
}

// SwapImage cambia la foto solo si nadie la cambió desde que se leyó.
func (r *SQLRepository) SwapImage(ctx context.Context, id int64, previous, name string) (bool, error) {
	result, err := r.db.ExecContext(ctx, `UPDATE spaces SET image_file = $1
		WHERE id = $2 AND active AND COALESCE(image_file, '') = $3`, name, id, previous)
	if err != nil {
		return false, err
	}
	updated, err := result.RowsAffected()
	return updated == 1, err
}

// Deactivate marca el espacio como inactivo, sin borrarlo.
func (r *SQLRepository) Deactivate(ctx context.Context, id int64) error {
	return r.changeActive(ctx, "UPDATE spaces SET active = FALSE WHERE id = $1 AND active", id)
}

const selectAllSpaces = "SELECT " + spaceColumns + ", active FROM spaces"

// ListByBranch devuelve todos los espacios de una sede ordenados por id.
func (r *SQLRepository) ListByBranch(ctx context.Context, branchID int64) ([]AdminSpace, error) {
	rows, err := r.db.QueryContext(ctx, selectAllSpaces+" WHERE branch_id = $1 ORDER BY id", branchID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	spaces := []AdminSpace{}
	for rows.Next() {
		var s AdminSpace
		if s.Space, err = scanSpace(rows, &s.Active); err != nil {
			return nil, err
		}
		spaces = append(spaces, s)
	}
	return spaces, rows.Err()
}

// Get devuelve un espacio, activo o no, o ErrNotFound.
func (r *SQLRepository) Get(ctx context.Context, id int64) (AdminSpace, error) {
	var s AdminSpace
	var err error
	s.Space, err = scanSpace(r.db.QueryRowContext(ctx, selectAllSpaces+" WHERE id = $1", id), &s.Active)
	if errors.Is(err, sql.ErrNoRows) {
		return AdminSpace{}, ErrNotFound
	}
	return s, err
}

// Reactivate vuelve a marcar como activo un espacio desactivado.
func (r *SQLRepository) Reactivate(ctx context.Context, id int64) error {
	return r.changeActive(ctx, "UPDATE spaces SET active = TRUE WHERE id = $1 AND NOT active", id)
}

// changeActive ejecuta un cambio y devuelve ErrNotFound si no afectó a ninguna fila.
func (r *SQLRepository) changeActive(ctx context.Context, query string, args ...any) error {
	result, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		return err
	}
	updated, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if updated == 0 {
		return ErrNotFound
	}
	return nil
}
