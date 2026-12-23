package space

import (
	"context"
	"strings"
	"unicode/utf8"

	"nidos/internal/auth"
)

const (
	maxNameLength        = 50
	maxDescriptionLength = 500
	maxCapacity          = 100
	// maxPrice son 1000 dólares en centavos.
	maxPrice = 100_000
)

// Input son los datos que envía un admin para crear o reemplazar un espacio.
// Los punteros distinguen un número no enviado del cero.
type Input struct {
	Name         string `json:"name"`
	Type         Type   `json:"type"`
	Description  string `json:"description"`
	Capacity     *int   `json:"capacity"`
	PricePerHour *int64 `json:"price_per_hour"`
}

// space valida los datos y construye el espacio.
func (in Input) space() (Space, error) {
	name, description := strings.TrimSpace(in.Name), strings.TrimSpace(in.Description)

	validType := in.Type == TypeDesk || in.Type == TypeMeetingRoom || in.Type == TypePrivateOffice
	if !validType || !validLength(name, maxNameLength) || !validLength(description, maxDescriptionLength) ||
		in.Capacity == nil || *in.Capacity < 1 || *in.Capacity > maxCapacity ||
		in.PricePerHour == nil || *in.PricePerHour < 0 || *in.PricePerHour > maxPrice {
		return Space{}, ErrInvalidInput
	}
	return Space{
		Name:         name,
		Type:         in.Type,
		Description:  description,
		Capacity:     *in.Capacity,
		PricePerHour: *in.PricePerHour,
	}, nil
}

func validLength(text string, max int) bool {
	length := utf8.RuneCountInString(text)
	return length >= 1 && length <= max
}

// Create añade un espacio a una sede del coworking del admin.
func (s *Service) Create(ctx context.Context, user auth.User, branchID int64, input Input) (Space, error) {
	if user.Role != auth.RoleAdmin {
		return Space{}, ErrForbidden
	}
	if err := s.authorizeBranch(ctx, user, branchID); err != nil {
		return Space{}, err
	}
	space, err := input.space()
	if err != nil {
		return Space{}, err
	}
	space.BranchID = branchID
	return s.repository.Create(ctx, space)
}

// Update reemplaza los datos de un espacio.
func (s *Service) Update(ctx context.Context, user auth.User, id int64, input Input) (Space, error) {
	current, err := s.managed(ctx, user, id)
	if err != nil {
		return Space{}, err
	}
	space, err := input.space()
	if err != nil {
		return Space{}, err
	}
	space.ID, space.BranchID, space.ImageFile = current.ID, current.BranchID, current.ImageFile
	return withImageURL(space), s.repository.Update(ctx, space)
}

// Deactivate deja de ofrecer un espacio. Sus reservas se conservan.
func (s *Service) Deactivate(ctx context.Context, user auth.User, id int64) error {
	if _, err := s.managed(ctx, user, id); err != nil {
		return err
	}
	return s.repository.Deactivate(ctx, id)
}

// ListForAdmin devuelve todos los espacios de una sede del admin, incluidos los desactivados.
func (s *Service) ListForAdmin(ctx context.Context, user auth.User, branchID int64) ([]AdminSpace, error) {
	if user.Role != auth.RoleAdmin {
		return nil, ErrForbidden
	}
	if err := s.authorizeBranch(ctx, user, branchID); err != nil {
		return nil, err
	}
	spaces, err := s.repository.ListByBranch(ctx, branchID)
	if err != nil {
		return nil, err
	}
	for i := range spaces {
		// La ruta de la foto es pública y no sirve las de los desactivados.
		if spaces[i].Active {
			spaces[i].Space = withImageURL(spaces[i].Space)
		}
	}
	return spaces, nil
}

// Reactivate vuelve a ofrecer un espacio desactivado.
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

// managed devuelve un espacio activo que el admin puede modificar.
func (s *Service) managed(ctx context.Context, user auth.User, id int64) (Space, error) {
	if user.Role != auth.RoleAdmin {
		return Space{}, ErrForbidden
	}
	space, err := s.repository.GetActive(ctx, id)
	if err != nil {
		return Space{}, err
	}
	return space, s.authorizeBranch(ctx, user, space.BranchID)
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
