// Package auth registra usuarios, inicia sesiones y protege las rutas.
package auth

import "errors"

var (
	ErrNotFound           = errors.New("user not found")
	ErrEmailTaken         = errors.New("email already registered")
	ErrInvalidInput       = errors.New("invalid input")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUserBlocked        = errors.New("user blocked")
	ErrInvalidToken       = errors.New("invalid token")
)

// Role define qué puede hacer un usuario.
type Role string

const (
	RoleMember Role = "member"
	RoleAdmin  Role = "admin"
)

// Status indica si el usuario puede usar la aplicación.
type Status string

const (
	StatusActive  Status = "active"
	StatusBlocked Status = "blocked"
)

// User es una cuenta de Nidos. La etiqueta "-" evita que un dato salga en JSON.
type User struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	Email        string `json:"email"`
	PasswordHash string `json:"-"`
	Role         Role   `json:"role"`
	Status       Status `json:"-"`
	// CoworkingID solo tiene valor en los admins.
	CoworkingID *int64 `json:"coworking_id,omitempty"`
}

// Session es el resultado de registrarse o iniciar sesión.
type Session struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}
