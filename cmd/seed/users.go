package main

import (
	"context"
	"database/sql"

	"nidos/internal/auth"
)

// Usuarios de prueba. coworking es el nombre del que administra cada admin.
var users = []struct {
	name      string
	email     string
	status    auth.Status
	coworking string
}{
	{"Test Member", "member@nidos.test", auth.StatusActive, ""},
	{"Blocked Member", "blocked@nidos.test", auth.StatusBlocked, ""},
	{"Manuela Admin", "admin.manuela@nidos.test", auth.StatusActive, "Manuela Valdez"},
	{"Mergamino Admin", "admin.mergamino@nidos.test", auth.StatusActive, "Mergamino"},
	{"Takuba Admin", "admin.takuba@nidos.test", auth.StatusActive, "Takuba Cafe"},
}

// seedUsers crea los usuarios, todos con la misma contraseña.
func seedUsers(ctx context.Context, tx *sql.Tx, hasher auth.PasswordHasher, password string,
	coworkingIDs map[string]int64) error {
	for _, user := range users {
		hash, err := hasher.Hash(password)
		if err != nil {
			return err
		}

		role := auth.RoleMember
		var coworkingID *int64
		if user.coworking != "" {
			id := coworkingIDs[user.coworking]
			role, coworkingID = auth.RoleAdmin, &id
		}

		_, err = tx.ExecContext(ctx, `INSERT INTO users
			(name, email, password_hash, role, status, coworking_id)
			VALUES ($1, $2, $3, $4, $5, $6)`,
			user.name, user.email, hash, role, user.status, coworkingID)
		if err != nil {
			return err
		}
	}
	return nil
}
