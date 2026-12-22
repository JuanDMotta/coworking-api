package coworking

import (
	"context"
	"errors"
	"testing"
)

// fakeRepository guarda los datos en memoria.
type fakeRepository struct {
	coworkings []Coworking
	branches   []Branch
}

func (f fakeRepository) List(context.Context) ([]Coworking, error) {
	return f.coworkings, nil
}

func (f fakeRepository) Exists(_ context.Context, id int64) (bool, error) {
	for _, c := range f.coworkings {
		if c.ID == id {
			return true, nil
		}
	}
	return false, nil
}

func (f fakeRepository) ListBranches(_ context.Context, coworkingID int64) ([]Branch, error) {
	branches := []Branch{}
	for _, b := range f.branches {
		if b.CoworkingID == coworkingID {
			branches = append(branches, b)
		}
	}
	return branches, nil
}

func TestListBranches(t *testing.T) {
	service := NewService(fakeRepository{
		coworkings: []Coworking{{ID: 1}, {ID: 2}},
		branches:   []Branch{{ID: 10, CoworkingID: 1}},
	})

	tests := []struct {
		name        string
		coworkingID int64
		wantCount   int
		wantErr     error
	}{
		{"with branches", 1, 1, nil},
		{"without branches", 2, 0, nil},
		{"unknown coworking", 9, 0, ErrNotFound},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			branches, err := service.ListBranches(context.Background(), test.coworkingID)
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("error = %v, want %v", err, test.wantErr)
			}
			if len(branches) != test.wantCount {
				t.Errorf("branches = %d, want %d", len(branches), test.wantCount)
			}
		})
	}
}
