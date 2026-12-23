package addon

import (
	"context"
	"database/sql"
	"errors"
)

// GetActive devuelve un servicio activo o ErrNotFound.
func (r *SQLRepository) GetActive(ctx context.Context, id int64) (Addon, error) {
	var a Addon
	err := r.db.QueryRowContext(ctx, `SELECT id, branch_id, name, description, price
		FROM services WHERE active AND id = $1`, id).
		Scan(&a.ID, &a.BranchID, &a.Name, &a.Description, &a.Price)
	if errors.Is(err, sql.ErrNoRows) {
		return Addon{}, ErrNotFound
	}
	return a, err
}

// Create guarda el servicio y lo devuelve con su id.
func (r *SQLRepository) Create(ctx context.Context, addon Addon) (Addon, error) {
	err := r.db.QueryRowContext(ctx, `INSERT INTO services (branch_id, name, description, price)
		VALUES ($1, $2, $3, $4) RETURNING id`,
		addon.BranchID, addon.Name, addon.Description, addon.Price).Scan(&addon.ID)
	return addon, err
}

// Update reemplaza los datos de un servicio activo.
func (r *SQLRepository) Update(ctx context.Context, addon Addon) error {
	return r.changeActive(ctx, "UPDATE services SET name = $1, description = $2, price = $3 WHERE id = $4 AND active",
		addon.Name, addon.Description, addon.Price, addon.ID)
}

// Deactivate marca el servicio como inactivo, sin borrarlo.
func (r *SQLRepository) Deactivate(ctx context.Context, id int64) error {
	return r.changeActive(ctx, "UPDATE services SET active = FALSE WHERE id = $1 AND active", id)
}

// ListByBranch devuelve todos los servicios de una sede ordenados por id.
func (r *SQLRepository) ListByBranch(ctx context.Context, branchID int64) ([]AdminAddon, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, branch_id, name, description, price, active
		FROM services WHERE branch_id = $1 ORDER BY id`, branchID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	addons := []AdminAddon{}
	for rows.Next() {
		var a AdminAddon
		if err := rows.Scan(&a.ID, &a.BranchID, &a.Name, &a.Description, &a.Price, &a.Active); err != nil {
			return nil, err
		}
		addons = append(addons, a)
	}
	return addons, rows.Err()
}

// Get devuelve un servicio, activo o no, o ErrNotFound.
func (r *SQLRepository) Get(ctx context.Context, id int64) (AdminAddon, error) {
	var a AdminAddon
	err := r.db.QueryRowContext(ctx, `SELECT id, branch_id, name, description, price, active
		FROM services WHERE id = $1`, id).
		Scan(&a.ID, &a.BranchID, &a.Name, &a.Description, &a.Price, &a.Active)
	if errors.Is(err, sql.ErrNoRows) {
		return AdminAddon{}, ErrNotFound
	}
	return a, err
}

// Reactivate vuelve a marcar como activo un servicio desactivado.
func (r *SQLRepository) Reactivate(ctx context.Context, id int64) error {
	return r.changeActive(ctx, "UPDATE services SET active = TRUE WHERE id = $1 AND NOT active", id)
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
