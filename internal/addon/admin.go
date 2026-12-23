package addon

import (
	"context"
	"strings"
	"unicode/utf8"

	"nidos/internal/auth"
)

const (
	maxNameLength        = 50
	maxDescriptionLength = 500
	// maxPrice son 1000 dólares en centavos.
	maxPrice = 100_000
)

// Input son los datos que envía un admin para crear o reemplazar un servicio.
type Input struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	// Price es un puntero para distinguir "no enviado" de gratis.
	Price *int64 `json:"price"`
}

// addon valida los datos y construye el servicio.
func (in Input) addon() (Addon, error) {
	name, description := strings.TrimSpace(in.Name), strings.TrimSpace(in.Description)

	if !validLength(name, maxNameLength) || !validLength(description, maxDescriptionLength) ||
		in.Price == nil || *in.Price < 0 || *in.Price > maxPrice {
		return Addon{}, ErrInvalidInput
	}
	return Addon{Name: name, Description: description, Price: *in.Price}, nil
}

func validLength(text string, max int) bool {
	length := utf8.RuneCountInString(text)
	return length >= 1 && length <= max
}

// Create añade un servicio a una sede del coworking del admin.
func (s *Service) Create(ctx context.Context, user auth.User, branchID int64, input Input) (Addon, error) {
	if user.Role != auth.RoleAdmin {
		return Addon{}, ErrForbidden
	}
	if err := s.authorizeBranch(ctx, user, branchID); err != nil {
		return Addon{}, err
	}
	addon, err := input.addon()
	if err != nil {
		return Addon{}, err
	}
	addon.BranchID = branchID
	return s.repository.Create(ctx, addon)
}

// Update reemplaza los datos de un servicio. Las reservas conservan su precio.
func (s *Service) Update(ctx context.Context, user auth.User, id int64, input Input) (Addon, error) {
	current, err := s.managed(ctx, user, id)
	if err != nil {
		return Addon{}, err
	}
	addon, err := input.addon()
	if err != nil {
		return Addon{}, err
	}
	addon.ID, addon.BranchID = current.ID, current.BranchID
	return addon, s.repository.Update(ctx, addon)
}

// Deactivate deja de ofrecer un servicio. Las reservas que lo tienen se conservan.
func (s *Service) Deactivate(ctx context.Context, user auth.User, id int64) error {
	if _, err := s.managed(ctx, user, id); err != nil {
		return err
	}
	return s.repository.Deactivate(ctx, id)
}

// ListForAdmin devuelve todos los servicios de una sede del admin, incluidos los desactivados.
func (s *Service) ListForAdmin(ctx context.Context, user auth.User, branchID int64) ([]AdminAddon, error) {
	if user.Role != auth.RoleAdmin {
		return nil, ErrForbidden
	}
	if err := s.authorizeBranch(ctx, user, branchID); err != nil {
		return nil, err
	}
	return s.repository.ListByBranch(ctx, branchID)
}

// Reactivate vuelve a ofrecer un servicio desactivado.
func (s *Service) Reactivate(ctx context.Context, user auth.User, id int64) error {
	if user.Role != auth.RoleAdmin {
		return ErrForbidden
	}
	current, err := s.repository.Get(ctx, id)
	if err != nil {
		return err
	}
	if err := s.authorizeBranch(ctx, user, current.BranchID); err != nil {
		return err
	}
	return s.repository.Reactivate(ctx, id)
}

// managed devuelve un servicio activo que el admin puede modificar.
func (s *Service) managed(ctx context.Context, user auth.User, id int64) (Addon, error) {
	if user.Role != auth.RoleAdmin {
		return Addon{}, ErrForbidden
	}
	addon, err := s.repository.GetActive(ctx, id)
	if err != nil {
		return Addon{}, err
	}
	return addon, s.authorizeBranch(ctx, user, addon.BranchID)
}

func (s *Service) authorizeBranch(ctx context.Context, user auth.User, branchID int64) error {
	coworkingID, found, err := s.branches.BranchOwner(ctx, branchID)
	if err != nil {
		return err
	}
	if !found {
		return ErrNotFound
	}
	if !user.Manages(coworkingID) {
		return ErrForbidden
	}
	return nil
}
