// Package addon permite consultar los servicios adicionales de cada sede.
package addon

import "errors"

var (
	// ErrBranchNotFound indica que la sede no existe al listar.
	ErrBranchNotFound = errors.New("branch not found")
	// ErrNotFound indica que el servicio o la sede no existen al administrar.
	ErrNotFound     = errors.New("service not found")
	ErrForbidden    = errors.New("forbidden")
	ErrInvalidInput = errors.New("invalid input")
)

// Addon es un servicio que se puede añadir a una reserva.
type Addon struct {
	ID          int64  `json:"id"`
	BranchID    int64  `json:"branch_id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	// Price es el precio por unidad, en centavos de dólar.
	Price int64 `json:"price"`
}

// AdminAddon es un servicio como lo ve su admin, que incluye los desactivados.
type AdminAddon struct {
	Addon
	Active bool `json:"active"`
}
