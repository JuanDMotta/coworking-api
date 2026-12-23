package addon

import (
	"context"
	"errors"
	"testing"
)

type fakeRepository []Addon

func (f fakeRepository) ListActiveByBranch(context.Context, int64) ([]Addon, error) {
	return f, nil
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

func (f fakeRepository) GetActive(_ context.Context, id int64) (Addon, error) {
	for _, a := range f {
		if a.ID == id {
			return a, nil
		}
	}
	return Addon{}, ErrNotFound
}

func (f fakeRepository) Create(_ context.Context, addon Addon) (Addon, error) {
	addon.ID = 50
	return addon, nil
}

func (f fakeRepository) Update(context.Context, Addon) error { return nil }

func (f fakeRepository) Deactivate(context.Context, int64) error { return nil }

// Los dobles tratan el id 2 como desactivado.
func (f fakeRepository) ListByBranch(context.Context, int64) ([]AdminAddon, error) {
	all := []AdminAddon{}
	for _, a := range f {
		all = append(all, AdminAddon{Addon: a, Active: a.ID != 2})
	}
	return all, nil
}

func (f fakeRepository) Get(ctx context.Context, id int64) (AdminAddon, error) {
	a, err := f.GetActive(ctx, id)
	return AdminAddon{Addon: a, Active: id != 2}, err
}

func (f fakeRepository) Reactivate(context.Context, int64) error { return nil }

func TestListByBranch(t *testing.T) {
	service := NewService(fakeRepository{{ID: 1}}, fakeBranches{10: true})

	addons, err := service.ListByBranch(context.Background(), 10)
	if err != nil || len(addons) != 1 {
		t.Errorf("ListByBranch() = %+v, %v", addons, err)
	}
	if _, err := service.ListByBranch(context.Background(), 99); !errors.Is(err, ErrBranchNotFound) {
		t.Errorf("unknown branch error = %v, want %v", err, ErrBranchNotFound)
	}
}
