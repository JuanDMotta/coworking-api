package coworking

import "context"

// Repository es lo que el service necesita para leer los datos.
type Repository interface {
	List(ctx context.Context) ([]Coworking, error)
	Exists(ctx context.Context, id int64) (bool, error)
	ListBranches(ctx context.Context, coworkingID int64) ([]Branch, error)
}

// Service aplica las reglas de coworkings y sedes.
type Service struct {
	repository Repository
}

// NewService crea el service.
func NewService(repository Repository) *Service {
	return &Service{repository: repository}
}

// List devuelve todos los coworkings.
func (s *Service) List(ctx context.Context) ([]Coworking, error) {
	return s.repository.List(ctx)
}

// ListBranches devuelve las sedes de un coworking que exista.
func (s *Service) ListBranches(ctx context.Context, coworkingID int64) ([]Branch, error) {
	exists, err := s.repository.Exists(ctx, coworkingID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, ErrNotFound
	}
	return s.repository.ListBranches(ctx, coworkingID)
}
