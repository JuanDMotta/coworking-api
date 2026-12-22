package space

import "context"

// Repository es lo que el service necesita para leer los espacios.
// Los espacios desactivados no se devuelven.
type Repository interface {
	ListActiveByBranch(ctx context.Context, branchID int64) ([]Space, error)
	GetActive(ctx context.Context, id int64) (Space, error)
	Create(ctx context.Context, space Space) (Space, error)
	// Update y Deactivate devuelven ErrNotFound si ya no está activo.
	Update(ctx context.Context, space Space) error
	Deactivate(ctx context.Context, id int64) error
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
}

// NewService crea el service.
func NewService(repository Repository, branches BranchChecker) *Service {
	return &Service{repository: repository, branches: branches}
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
	return s.repository.ListActiveByBranch(ctx, branchID)
}

// Get devuelve un espacio disponible.
func (s *Service) Get(ctx context.Context, id int64) (Space, error) {
	return s.repository.GetActive(ctx, id)
}
