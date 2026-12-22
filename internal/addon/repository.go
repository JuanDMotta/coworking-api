package addon

import (
	"context"
	"database/sql"
)

// SQLRepository lee servicios en SQLite o PostgreSQL.
type SQLRepository struct {
	db *sql.DB
}

// NewSQLRepository crea el repositorio.
func NewSQLRepository(db *sql.DB) *SQLRepository {
	return &SQLRepository{db: db}
}

// ListActiveByBranch devuelve los servicios activos de una sede ordenados por id.
func (r *SQLRepository) ListActiveByBranch(ctx context.Context, branchID int64) ([]Addon, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, branch_id, name, description, price
		FROM services WHERE active AND branch_id = $1 ORDER BY id`, branchID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	addons := []Addon{}
	for rows.Next() {
		var a Addon
		if err := rows.Scan(&a.ID, &a.BranchID, &a.Name, &a.Description, &a.Price); err != nil {
			return nil, err
		}
		addons = append(addons, a)
	}
	return addons, rows.Err()
}
