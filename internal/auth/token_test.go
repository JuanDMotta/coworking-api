package auth

import (
	"errors"
	"strings"
	"testing"
	"time"
)

const testSecret = "test-secret-with-at-least-32-chars"

func TestTokens(t *testing.T) {
	now := time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	tokens := NewTokens(testSecret, clock)

	token, err := tokens.Issue(7)
	if err != nil {
		t.Fatal(err)
	}
	if id, err := tokens.Verify(token); err != nil || id != 7 {
		t.Fatalf("Verify() = %d, %v, want 7", id, err)
	}

	parts := strings.Split(token, ".")
	otherClaims := tokenEncoding.EncodeToString([]byte(`{"sub":"1","exp":9999999999}`))
	noneHeader := tokenEncoding.EncodeToString([]byte(`{"alg":"none","typ":"JWT"}`))
	foreign, err := NewTokens("another-secret-with-32-characters!", clock).Issue(7)
	if err != nil {
		t.Fatal(err)
	}

	invalid := map[string]string{
		"empty":            "",
		"changed claims":   parts[0] + "." + otherClaims + "." + parts[2],
		"algorithm none":   noneHeader + "." + parts[1] + ".",
		"signed elsewhere": foreign,
	}
	for name, value := range invalid {
		if _, err := tokens.Verify(value); !errors.Is(err, ErrInvalidToken) {
			t.Errorf("%s: error = %v, want %v", name, err, ErrInvalidToken)
		}
	}

	// Justo al cumplir las 8 horas ya no sirve.
	now = now.Add(TokenTTL)
	if _, err := tokens.Verify(token); !errors.Is(err, ErrInvalidToken) {
		t.Errorf("expired: error = %v, want %v", err, ErrInvalidToken)
	}
}
