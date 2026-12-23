package space

import "context"

// Repository es lo que el service necesita para leer los espacios.
// Salvo ListByBranch y Get, las lecturas no devuelven los desactivados.
type Repository interface {
	ListActiveByBranch(ctx context.Context, branchID int64) ([]Space, error)
	GetActive(ctx context.Context, id int64) (Space, error)
	Create(ctx context.Context, space Space) (Space, error)
	// Update y Deactivate devuelven ErrNotFound si ya no está activo.
	Update(ctx context.Context, space Space) error
	Deactivate(ctx context.Context, id int64) error
	ListByBranch(ctx context.Context, branchID int64) ([]AdminSpace, error)
	Get(ctx context.Context, id int64) (AdminSpace, error)
	// Reactivate devuelve ErrNotFound si no está desactivado.
	Reactivate(ctx context.Context, id int64) error
	// SwapImage cambia la foto solo si sigue siendo previous.
	SwapImage(ctx context.Context, id int64, previous, name string) (bool, error)
}

// BranchChecker indica si una sede existe y a qué coworking pertenece.
type BranchChecker interface {
	BranchExists(ctx context.Context, id int64) (bool, error)
	BranchOwner(ctx context.Context, id int64) (coworkingID int64, found bool, err error)
}

// Service aplica las reglas de los espacios.
type Service struct {
	repository Repository
	branches   BranchChecker
	images     ImageStore
}

// NewService crea el service.
func NewService(repository Repository, branches BranchChecker, images ImageStore) *Service {
	return &Service{repository: repository, branches: branches, images: images}
}

// ListByBranch devuelve los espacios disponibles de una sede que exista.
func (s *Service) ListByBranch(ctx context.Context, branchID int64) ([]Space, error) {
	exists, err := s.branches.BranchExists(ctx, branchID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, ErrNotFound
	}
	spaces, err := s.repository.ListActiveByBranch(ctx, branchID)
	if err != nil {
		return nil, err
	}
	for i := range spaces {
		spaces[i] = withImageURL(spaces[i])
	}
	return spaces, nil
}

// Get devuelve un espacio disponible.
func (s *Service) Get(ctx context.Context, id int64) (Space, error) {
	space, err := s.repository.GetActive(ctx, id)
	return withImageURL(space), err
}
