package auth

import (
	"context"
	"errors"
	"net/mail"
	"strings"
	"unicode/utf8"
)

const (
	maxNameLength     = 50
	minPasswordLength = 8
	maxPasswordLength = 20
	maxEmailLength    = 254
)

// Repository es lo que el service necesita para guardar y leer usuarios.
type Repository interface {
	// Create guarda el usuario o devuelve ErrEmailTaken.
	Create(ctx context.Context, user User) (User, error)
	FindByEmail(ctx context.Context, email string) (User, error)
	FindByID(ctx context.Context, id int64) (User, error)
}

// Service aplica las reglas de registro y acceso.
type Service struct {
	repository Repository
	hasher     PasswordHasher
	tokens     *Tokens
}

// NewService crea el service.
func NewService(repository Repository, hasher PasswordHasher, tokens *Tokens) *Service {
	return &Service{repository: repository, hasher: hasher, tokens: tokens}
}

// Register crea un miembro y le inicia la sesión.
func (s *Service) Register(ctx context.Context, name, email, password string) (Session, error) {
	name = strings.TrimSpace(name)
	email = normalizeEmail(email)

	nameLength := utf8.RuneCountInString(name)
	if nameLength < 1 || nameLength > maxNameLength || !validEmail(email) || !ValidPassword(password) {
		return Session{}, ErrInvalidInput
	}

	hash, err := s.hasher.Hash(password)
	if err != nil {
		return Session{}, err
	}
	// El registro público siempre crea un miembro.
	user, err := s.repository.Create(ctx, User{
		Name:         name,
		Email:        email,
		PasswordHash: hash,
		Role:         RoleMember,
		Status:       StatusActive,
	})
	if err != nil {
		return Session{}, err
	}
	return s.newSession(user)
}

// Login comprueba las credenciales y crea una sesión.
func (s *Service) Login(ctx context.Context, email, password string) (Session, error) {
	email = normalizeEmail(email)
	if email == "" || password == "" {
		return Session{}, ErrInvalidInput
	}

	user, err := s.repository.FindByEmail(ctx, email)
	if errors.Is(err, ErrNotFound) {
		// Se hace el mismo trabajo para que el tiempo no delate el correo.
		s.hasher.Verify(password, s.hasher.dummyHash())
		return Session{}, ErrInvalidCredentials
	}
	if err != nil {
		return Session{}, err
	}
	if !s.hasher.Verify(password, user.PasswordHash) {
		return Session{}, ErrInvalidCredentials
	}
	// El bloqueo se revisa después de la contraseña.
	if user.Status == StatusBlocked {
		return Session{}, ErrUserBlocked
	}
	return s.newSession(user)
}

// Authenticate devuelve el usuario de un token. Lee la base cada vez, así un
// bloqueo tiene efecto aunque el token se haya emitido antes.
func (s *Service) Authenticate(ctx context.Context, token string) (User, error) {
	userID, err := s.tokens.Verify(token)
	if err != nil {
		return User{}, err
	}
	user, err := s.repository.FindByID(ctx, userID)
	if errors.Is(err, ErrNotFound) {
		return User{}, ErrInvalidToken
	}
	if err != nil {
		return User{}, err
	}
	if user.Status == StatusBlocked {
		return User{}, ErrUserBlocked
	}
	return user, nil
}

// ValidPassword indica si la contraseña tiene un largo permitido.
func ValidPassword(password string) bool {
	length := utf8.RuneCountInString(password)
	return length >= minPasswordLength && length <= maxPasswordLength
}

func (s *Service) newSession(user User) (Session, error) {
	token, err := s.tokens.Issue(user.ID)
	if err != nil {
		return Session{}, err
	}
	return Session{Token: token, User: user}, nil
}

// normalizeEmail hace que las mayúsculas no creen cuentas distintas.
func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func validEmail(email string) bool {
	// ParseAddress también acepta "Nombre <correo>": se exige solo el correo.
	address, err := mail.ParseAddress(email)
	return err == nil && address.Address == email && len(email) <= maxEmailLength
}
