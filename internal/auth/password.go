package auth

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
)

const (
	// DefaultIterations es el coste de PBKDF2 con SHA-256.
	DefaultIterations = 600_000

	hashScheme = "pbkdf2-sha256"
	saltLength = 16
	keyLength  = 32
)

var encoding = base64.RawStdEncoding

// PasswordHasher guarda y verifica contraseñas.
type PasswordHasher struct {
	// Iterations permite usar un coste bajo en las pruebas.
	Iterations int
}

// Hash devuelve "esquema$iteraciones$sal$clave", con una sal aleatoria.
func (h PasswordHasher) Hash(password string) (string, error) {
	salt := make([]byte, saltLength)
	// rand.Read nunca devuelve error: si falla el sistema, detiene el programa.
	rand.Read(salt)

	key, err := pbkdf2.Key(sha256.New, password, salt, h.Iterations, keyLength)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return format(h.Iterations, salt, key), nil
}

// Verify indica si password corresponde al hash guardado.
func (h PasswordHasher) Verify(password, hash string) bool {
	parts := strings.Split(hash, "$")
	if len(parts) != 4 || parts[0] != hashScheme {
		return false
	}
	iterations, err := strconv.Atoi(parts[1])
	if err != nil || iterations < 1 {
		return false
	}
	salt, err := encoding.DecodeString(parts[2])
	if err != nil {
		return false
	}
	want, err := encoding.DecodeString(parts[3])
	if err != nil || len(want) == 0 {
		return false
	}
	got, err := pbkdf2.Key(sha256.New, password, salt, iterations, len(want))
	if err != nil {
		return false
	}
	// Comparar en tiempo constante no revela cuántos bytes coinciden.
	return subtle.ConstantTimeCompare(got, want) == 1
}

// dummyHash no corresponde a ninguna contraseña. Verificarlo cuesta lo mismo
// que verificar uno real.
func (h PasswordHasher) dummyHash() string {
	return format(h.Iterations, make([]byte, saltLength), make([]byte, keyLength))
}

func format(iterations int, salt, key []byte) string {
	return fmt.Sprintf("%s$%d$%s$%s", hashScheme, iterations,
		encoding.EncodeToString(salt), encoding.EncodeToString(key))
}
