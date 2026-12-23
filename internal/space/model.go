// Package space permite consultar los espacios de cada sede.
package space

import "errors"

var (
	// ErrNotFound indica que el espacio o la sede no existen.
	ErrNotFound      = errors.New("space not found")
	ErrForbidden     = errors.New("forbidden")
	ErrInvalidInput  = errors.New("invalid input")
	ErrImageTooLarge = errors.New("image too large")
	ErrInvalidImage  = errors.New("invalid image")
)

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
	// ImageURL solo tiene valor si el espacio tiene foto.
	ImageURL  string `json:"image_url,omitempty"`
	ImageFile string `json:"-"`
}

// AdminSpace es un espacio como lo ve su admin, que incluye los desactivados.
type AdminSpace struct {
	Space
	Active bool `json:"active"`
}
