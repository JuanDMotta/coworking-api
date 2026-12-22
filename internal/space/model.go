// Package space permite consultar los espacios de cada sede.
package space

import "errors"

// ErrNotFound indica que el espacio o la sede no existen.
var ErrNotFound = errors.New("space not found")

// Type es la clase de espacio.
type Type string

const (
	TypeDesk          Type = "desk"
	TypeMeetingRoom   Type = "meeting_room"
	TypePrivateOffice Type = "private_office"
)

// Space es un lugar que se puede reservar por horas.
type Space struct {
	ID          int64  `json:"id"`
	BranchID    int64  `json:"branch_id"`
	Name        string `json:"name"`
	Type        Type   `json:"type"`
	Description string `json:"description"`
	Capacity    int    `json:"capacity"`
	// PricePerHour está en centavos de dólar.
	PricePerHour int64 `json:"price_per_hour"`
}
