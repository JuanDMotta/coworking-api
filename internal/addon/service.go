package addon

import "context"

// Repository es lo que el service necesita para leer los servicios.
type Repository interface {
	// ListActiveByBranch no devuelve los servicios desactivados.
	ListActiveByBranch(ctx context.Context, branchID int64) ([]Addon, error)
	// GetActive, Update y Deactivate devuelven ErrNotFound si no está activo.
	GetActive(ctx context.Context, id int64) (Addon, error)
	Create(ctx context.Context, addon Addon) (Addon, error)
	Update(ctx context.Context, addon Addon) error
	Deactivate(ctx context.Context, id int64) error
	// ListByBranch y Get incluyen los desactivados.
	ListByBranch(ctx context.Context, branchID int64) ([]AdminAddon, error)
	Get(ctx context.Context, id int64) (AdminAddon, error)
	// Reactivate devuelve ErrNotFound si no está desactivado.
	Reactivate(ctx context.Context, id int64) error
}

// BranchChecker indica si una sede existe y a qué coworking pertenece.
type BranchChecker interface {
	BranchExists(ctx context.Context, id int64) (bool, error)
	BranchOwner(ctx context.Context, id int64) (coworkingID int64, found bool, err error)
}

// Service aplica las reglas de los servicios adicionales.
type Service struct {
	repository Repository
	branches   BranchChecker
}

// NewService crea el service.
func NewService(repository Repository, branches BranchChecker) *Service {
	return &Service{repository: repository, branches: branches}
}

// ListByBranch devuelve los servicios disponibles de una sede que exista.
func (s *Service) ListByBranch(ctx context.Context, branchID int64) ([]Addon, error) {
	exists, err := s.branches.BranchExists(ctx, branchID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, ErrBranchNotFound
	}
	return s.repository.ListActiveByBranch(ctx, branchID)
}
