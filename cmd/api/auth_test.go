package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"nidos/internal/auth"
	"nidos/internal/platform/config"
	"nidos/internal/platform/database/dbtest"
)

// send hace una petición con cuerpo y token opcionales.
func send(handler http.Handler, method, path, token, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}

// expect comprueba el estado y, si se indica, el código de error.
func expect(t *testing.T, response *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	if response.Code != status || (code != "" && !strings.Contains(response.Body.String(), `"code":"`+code+`"`)) {
		t.Errorf("response = %d %s, want %d %s", response.Code, response.Body, status, code)
	}
}

func TestAuthFlow(t *testing.T) {
	db := dbtest.NewSQLite(t)
	handler := newHandler(db, config.Config{
		DBDriver:  config.DriverSQLite,
		JWTSecret: "test-secret-with-at-least-32-chars",
	})

	// El rol enviado por el cliente se ignora.
	registered := send(handler, http.MethodPost, "/api/auth/register", "",
		`{"name":"Ana","email":"ana@nidos.test","password":"password1","role":"admin"}`)
	expect(t, registered, http.StatusCreated, "")
	if body := registered.Body.String(); strings.Contains(body, "password") || strings.Contains(body, "coworking_id") {
		t.Errorf("unexpected fields in %s", body)
	}

	expect(t, send(handler, http.MethodPost, "/api/auth/register", "",
		`{"name":"Ana","email":"ana@nidos.test","password":"password1"}`), http.StatusConflict, "EMAIL_TAKEN")
	expect(t, send(handler, http.MethodPost, "/api/auth/register", "", `{`), http.StatusBadRequest, "INVALID_INPUT")

	login := `{"email":"ana@nidos.test","password":"password1"}`
	response := send(handler, http.MethodPost, "/api/auth/login", "", login)
	expect(t, response, http.StatusOK, "")
	var session auth.Session
	if err := json.Unmarshal(response.Body.Bytes(), &session); err != nil {
		t.Fatal(err)
	}
	if session.User.Role != auth.RoleMember {
		t.Errorf("role = %q, want %q", session.User.Role, auth.RoleMember)
	}

	expect(t, send(handler, http.MethodPost, "/api/auth/login", "",
		`{"email":"ana@nidos.test","password":"wrong-password"}`), http.StatusUnauthorized, "INVALID_CREDENTIALS")
	expect(t, send(handler, http.MethodGet, "/api/me", session.Token, ""), http.StatusOK, "")
	expect(t, send(handler, http.MethodGet, "/api/me", "", ""), http.StatusUnauthorized, "UNAUTHORIZED")
	expect(t, send(handler, http.MethodGet, "/api/me", "bad.token.value", ""), http.StatusUnauthorized, "UNAUTHORIZED")

	if _, err := db.Exec("UPDATE users SET status = 'blocked'"); err != nil {
		t.Fatal(err)
	}
	// El token emitido antes del bloqueo deja de funcionar.
	expect(t, send(handler, http.MethodGet, "/api/me", session.Token, ""), http.StatusForbidden, "USER_BLOCKED")
	expect(t, send(handler, http.MethodPost, "/api/auth/login", "", login), http.StatusForbidden, "USER_BLOCKED")
}
