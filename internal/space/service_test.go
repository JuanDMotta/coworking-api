package space

import (
	"context"
	"errors"
	"testing"
)

// fakeRepository guarda los espacios activos en memoria.
type fakeRepository struct{ spaces []Space }

func (f fakeRepository) ListActiveByBranch(_ context.Context, branchID int64) ([]Space, error) {
	spaces := []Space{}
	for _, s := range f.spaces {
		if s.BranchID == branchID {
			spaces = append(spaces, s)
		}
	}
	return spaces, nil
}

func (f fakeRepository) GetActive(_ context.Context, id int64) (Space, error) {
	for _, s := range f.spaces {
		if s.ID == id {
			return s, nil
		}
	}
	return Space{}, ErrNotFound
}

// fakeBranches contiene los id de las sedes que existen.
type fakeBranches map[int64]bool

// Todas las sedes falsas son del coworking 1.
func (f fakeBranches) BranchOwner(_ context.Context, id int64) (int64, bool, error) {
	return 1, f[id], nil
}

func (f fakeBranches) BranchExists(_ context.Context, id int64) (bool, error) {
	return f[id], nil
}

func (f fakeRepository) Create(_ context.Context, space Space) (Space, error) {
	space.ID = 50
	return space, nil
}

func (f fakeRepository) Update(context.Context, Space) error { return nil }

func (f fakeRepository) Deactivate(context.Context, int64) error { return nil }

func (f fakeRepository) SwapImage(context.Context, int64, string, string) (bool, error) {
	return true, nil
}

// Los dobles tratan el id 2 como desactivado.
func (f fakeRepository) ListByBranch(context.Context, int64) ([]AdminSpace, error) {
	all := []AdminSpace{}
	for _, s := range f.spaces {
		all = append(all, AdminSpace{Space: s, Active: s.ID != 2})
	}
	return all, nil
}

func (f fakeRepository) Get(ctx context.Context, id int64) (AdminSpace, error) {
	s, err := f.GetActive(ctx, id)
	return AdminSpace{Space: s, Active: id != 2}, err
}

func (f fakeRepository) Reactivate(context.Context, int64) error { return nil }

func TestListByBranch(t *testing.T) {
	service := NewService(
		fakeRepository{spaces: []Space{{ID: 1, BranchID: 10}}},
		fakeBranches{10: true, 20: true},
		nil,
	)

	tests := []struct {
		name      string
		branchID  int64
		wantCount int
		wantErr   error
	}{
		{"with spaces", 10, 1, nil},
		{"without spaces", 20, 0, nil},
		{"unknown branch", 99, 0, ErrNotFound},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			spaces, err := service.ListByBranch(context.Background(), test.branchID)
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("error = %v, want %v", err, test.wantErr)
			}
			if len(spaces) != test.wantCount {
				t.Errorf("spaces = %d, want %d", len(spaces), test.wantCount)
			}
		})
	}
}

func TestGetUnknownSpace(t *testing.T) {
	service := NewService(fakeRepository{}, fakeBranches{}, nil)

	if _, err := service.Get(context.Background(), 1); !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want %v", err, ErrNotFound)
	}
}
