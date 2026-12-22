package auth

import (
	"context"
	"database/sql"
	"errors"
	"reflect"
	"testing"

	"nidos/internal/platform/database/dbtest"
)

func TestSQLRepository(t *testing.T) {
	dbtest.Run(t, func(t *testing.T, db *sql.DB) {
		ctx := context.Background()
		repository := NewSQLRepository(db)

		if _, err := db.Exec("INSERT INTO coworkings (id, name) VALUES (1, 'First')"); err != nil {
			t.Fatal(err)
		}

		coworkingID := int64(1)
		for _, user := range []User{
			{Name: "Member", Email: "member@nidos.test", PasswordHash: "h", Role: RoleMember, Status: StatusActive},
			{Name: "Admin", Email: "admin@nidos.test", PasswordHash: "h", Role: RoleAdmin, Status: StatusBlocked, CoworkingID: &coworkingID},
		} {
			created, err := repository.Create(ctx, user)
			if err != nil {
				t.Fatal(err)
			}

			byID, err := repository.FindByID(ctx, created.ID)
			if err != nil || !reflect.DeepEqual(byID, created) {
				t.Errorf("FindByID() = %+v, %v, want %+v", byID, err, created)
			}
			byEmail, err := repository.FindByEmail(ctx, user.Email)
			if err != nil || !reflect.DeepEqual(byEmail, created) {
				t.Errorf("FindByEmail() = %+v, %v, want %+v", byEmail, err, created)
			}
		}

		duplicate := User{Name: "Other", Email: "member@nidos.test", PasswordHash: "h", Role: RoleMember, Status: StatusActive}
		if _, err := repository.Create(ctx, duplicate); !errors.Is(err, ErrEmailTaken) {
			t.Errorf("Create(duplicate) error = %v, want %v", err, ErrEmailTaken)
		}
		if _, err := repository.FindByID(ctx, 999); !errors.Is(err, ErrNotFound) {
			t.Errorf("FindByID(unknown) error = %v, want %v", err, ErrNotFound)
		}
	})
}
