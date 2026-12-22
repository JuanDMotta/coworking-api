package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"strconv"
	"strings"
	"time"
)

// TokenTTL es la duración de una sesión.
const TokenTTL = 8 * time.Hour

var tokenEncoding = base64.RawURLEncoding

type tokenHeader struct {
	Algorithm string `json:"alg"`
	Type      string `json:"typ"`
}

// tokenClaims solo identifica al usuario. El rol y el estado se leen de la
// base en cada petición.
type tokenClaims struct {
	Subject   string `json:"sub"`
	IssuedAt  int64  `json:"iat"`
	ExpiresAt int64  `json:"exp"`
}

// Tokens firma y verifica JWT con HS256.
type Tokens struct {
	secret []byte
	now    func() time.Time
}

// NewTokens crea el firmador. now es el reloj, que las pruebas pueden fijar.
func NewTokens(secret string, now func() time.Time) *Tokens {
	return &Tokens{secret: []byte(secret), now: now}
}

// Issue crea un token para el usuario.
func (t *Tokens) Issue(userID int64) (string, error) {
	header, err := encodeSegment(tokenHeader{Algorithm: "HS256", Type: "JWT"})
	if err != nil {
		return "", err
	}
	now := t.now()
	claims, err := encodeSegment(tokenClaims{
		Subject:   strconv.FormatInt(userID, 10),
		IssuedAt:  now.Unix(),
		ExpiresAt: now.Add(TokenTTL).Unix(),
	})
	if err != nil {
		return "", err
	}

	unsigned := header + "." + claims
	return unsigned + "." + tokenEncoding.EncodeToString(t.sign(unsigned)), nil
}

// Verify comprueba el algoritmo, la firma y la caducidad, y devuelve el id
// del usuario.
func (t *Tokens) Verify(token string) (int64, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return 0, ErrInvalidToken
	}

	// Solo se acepta HS256: el token no puede elegir cómo se verifica.
	var header tokenHeader
	if err := decodeSegment(parts[0], &header); err != nil || header.Algorithm != "HS256" {
		return 0, ErrInvalidToken
	}

	signature, err := tokenEncoding.DecodeString(parts[2])
	if err != nil || !hmac.Equal(signature, t.sign(parts[0]+"."+parts[1])) {
		return 0, ErrInvalidToken
	}

	var claims tokenClaims
	if err := decodeSegment(parts[1], &claims); err != nil || t.now().Unix() >= claims.ExpiresAt {
		return 0, ErrInvalidToken
	}

	userID, err := strconv.ParseInt(claims.Subject, 10, 64)
	if err != nil {
		return 0, ErrInvalidToken
	}
	return userID, nil
}

func (t *Tokens) sign(data string) []byte {
	mac := hmac.New(sha256.New, t.secret)
	mac.Write([]byte(data))
	return mac.Sum(nil)
}

func encodeSegment(value any) (string, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	return tokenEncoding.EncodeToString(data), nil
}

func decodeSegment(segment string, target any) error {
	data, err := tokenEncoding.DecodeString(segment)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, target)
}
