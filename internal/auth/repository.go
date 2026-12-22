package auth

import (
	"context"
	"database/sql"
	"errors"
)

const selectUsers = `SELECT id, name, email, password_hash, role, status, coworking_id FROM users`

// SQLRepository guarda usuarios en SQLite o PostgreSQL.
type SQLRepository struct {
	db *sql.DB
}

// NewSQLRepository crea el repositorio.
func NewSQLRepository(db *sql.DB) *SQLRepository {
	return &SQLRepository{db: db}
}

// Create guarda el usuario y lo devuelve con su id.
func (r *SQLRepository) Create(ctx context.Context, user User) (User, error) {
	// Con ON CONFLICT, un correo repetido no devuelve ninguna fila. Así se
	// detecta igual en ambos motores, sin depender de sus códigos de error.
	err := r.db.QueryRowContext(ctx, `INSERT INTO users
		(name, email, password_hash, role, status, coworking_id)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (email) DO NOTHING
		RETURNING id`,
		user.Name, user.Email, user.PasswordHash, user.Role, user.Status, user.CoworkingID).Scan(&user.ID)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrEmailTaken
	}
	if err != nil {
		return User{}, err
	}
	return user, nil
}

// FindByEmail busca un usuario por su correo normalizado.
func (r *SQLRepository) FindByEmail(ctx context.Context, email string) (User, error) {
	return r.find(ctx, selectUsers+" WHERE email = $1", email)
}

// FindByID busca un usuario por su id.
func (r *SQLRepository) FindByID(ctx context.Context, id int64) (User, error) {
	return r.find(ctx, selectUsers+" WHERE id = $1", id)
}

func (r *SQLRepository) find(ctx context.Context, query string, arg any) (User, error) {
	var u User
	err := r.db.QueryRowContext(ctx, query, arg).Scan(
		&u.ID, &u.Name, &u.Email, &u.PasswordHash, &u.Role, &u.Status, &u.CoworkingID)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrNotFound
	}
	return u, err
}
