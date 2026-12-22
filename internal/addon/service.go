package addon

import "context"

// Repository es lo que el service necesita para leer los servicios.
type Repository interface {
	// ListActiveByBranch no devuelve los servicios desactivados.
	ListActiveByBranch(ctx context.Context, branchID int64) ([]Addon, error)
}

// BranchChecker indica si una sede existe.
type BranchChecker interface {
	BranchExists(ctx context.Context, id int64) (bool, error)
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
