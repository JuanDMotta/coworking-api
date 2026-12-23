// Package booking gestiona las reservas de espacios.
package booking

import (
	"errors"
	"time"

	"nidos/internal/auth"
)

var (
	ErrSpaceNotFound       = errors.New("space not found")
	ErrInvalidInput        = errors.New("invalid input")
	ErrForbidden           = errors.New("forbidden")
	ErrNotFound            = errors.New("booking not found")
	ErrAlreadyCancelled    = errors.New("booking already cancelled")
	ErrCancelTooLate       = errors.New("too late to cancel")
	ErrChangeTooLate       = errors.New("too late to change")
	ErrBookingEnded        = errors.New("booking ended")
	ErrServiceNotInBranch  = errors.New("service not in branch")
	ErrOutsideOpeningHours = errors.New("outside opening hours")
	ErrInPast              = errors.New("booking in the past")
	ErrTooFar              = errors.New("booking too far ahead")
	ErrSlotTaken           = errors.New("slot taken")
)

// Status indica si la reserva sigue vigente.
type Status string

const (
	StatusActive    Status = "active"
	StatusCancelled Status = "cancelled"
)

// Booking es la reserva de un espacio durante horas completas.
type Booking struct {
	ID      int64 `json:"id"`
	SpaceID int64 `json:"space_id"`
	UserID  int64 `json:"-"`
	// StartsAt y EndsAt van en la zona horaria de la sede.
	StartsAt time.Time `json:"starts_at"`
	EndsAt   time.Time `json:"ends_at"`
	Status   Status    `json:"status"`
	// Los precios son los vigentes al reservar, en centavos de dólar.
	PricePerHour int64 `json:"price_per_hour"`
	TotalPrice   int64 `json:"total_price"`
	// Los nombres sirven para mostrar la reserva sin más consultas.
	SpaceName     string `json:"space_name"`
	BranchName    string `json:"branch_name"`
	CoworkingName string `json:"coworking_name"`
	// Services son los servicios adicionales pedidos.
	Services []BookedService `json:"services"`
	BranchID int64           `json:"branch_id"`
	// CancelledBy es "member" o "admin", y solo tiene valor en las canceladas.
	CancelledBy auth.Role `json:"cancelled_by,omitempty"`
	CoworkingID int64     `json:"-"`
	MemberName  string    `json:"-"`
	MemberEmail string    `json:"-"`
	// VerificationURL solo se envía en el detalle, a su dueño.
	VerificationURL  string `json:"verification_url,omitempty"`
	VerificationCode string `json:"-"`
	Timezone         string `json:"-"`
}

// Verification es lo que ve cualquiera que tenga el enlace del QR. No incluye
// datos personales ni precios.
type Verification struct {
	CoworkingName string    `json:"coworking_name"`
	BranchName    string    `json:"branch_name"`
	SpaceName     string    `json:"space_name"`
	StartsAt      time.Time `json:"starts_at"`
	EndsAt        time.Time `json:"ends_at"`
	Status        Status    `json:"status"`
}

// Space reúne los datos de un espacio que se necesitan para reservarlo.
type Space struct {
	BranchID      int64
	PricePerHour  int64
	Timezone      string
	OpeningHour   int
	ClosingHour   int
	Name          string
	BranchName    string
	CoworkingName string
}

// BookedService es un servicio de una reserva, con el precio por unidad que
// tenía al añadirse.
type BookedService struct {
	ServiceID int64  `json:"service_id"`
	Name      string `json:"name"`
	Quantity  int    `json:"quantity"`
	UnitPrice int64  `json:"unit_price"`
}

// ServiceInfo reúne los datos de un servicio que se necesitan para pedirlo.
type ServiceInfo struct {
	BranchID int64
	Name     string
	Price    int64
	Active   bool
}

// ServiceRequest es un servicio pedido por el cliente.
type ServiceRequest struct {
	ServiceID int64 `json:"service_id"`
	Quantity  int   `json:"quantity"`
}

// Period es un intervalo ocupado. El final no está incluido.
type Period struct {
	Start time.Time
	End   time.Time
}

// Slot indica si una hora del día se puede reservar.
type Slot struct {
	Hour      int  `json:"hour"`
	Available bool `json:"available"`
}

// Request son los datos que envía el cliente para reservar. La fecha y la hora
// son las de la sede.
type Request struct {
	SpaceID int64  `json:"space_id"`
	Date    string `json:"date"`
	// StartHour es un puntero para distinguir "no enviado" de la hora 0.
	StartHour *int `json:"start_hour"`
	Hours     int  `json:"hours"`
	// Services es opcional.
	Services []ServiceRequest `json:"services"`
}
