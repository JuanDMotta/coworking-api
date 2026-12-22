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

func (f fakeBranches) BranchExists(_ context.Context, id int64) (bool, error) {
	return f[id], nil
}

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
