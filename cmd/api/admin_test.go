package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"nidos/internal/auth"
	"nidos/internal/platform/config"
	"nidos/internal/platform/database/dbtest"
)

func TestAdminFlow(t *testing.T) {
	db := dbtest.NewSQLite(t)
	for _, query := range []string{
		"INSERT INTO coworkings (name) VALUES ('First'), ('Second')",
		`INSERT INTO branches (coworking_id, name, address, timezone, opening_hour, closing_hour)
			VALUES (1, 'Downtown', '100 Main St', 'America/Mexico_City', 8, 20)`,
	} {
		if _, err := db.Exec(query); err != nil {
			t.Fatal(err)
		}
	}
	handler := newHandler(db, config.Config{
		DBDriver:  config.DriverSQLite,
		JWTSecret: "test-secret-with-at-least-32-chars",
	})

	// Registra un usuario y, si se indica un coworking, lo convierte en admin.
	login := func(name string, coworkingID int) string {
		t.Helper()
		email := name + "@nidos.test"
		response := send(handler, http.MethodPost, "/api/auth/register", "",
			fmt.Sprintf(`{"name":%q,"email":%q,"password":"password1"}`, name, email))
		var session auth.Session
		if err := json.Unmarshal(response.Body.Bytes(), &session); err != nil {
			t.Fatal(err)
		}
		if coworkingID != 0 {
			if _, err := db.Exec("UPDATE users SET role = 'admin', coworking_id = $1 WHERE email = $2",
				coworkingID, email); err != nil {
				t.Fatal(err)
			}
		}
		return session.Token
	}
	owner, other, member := login("owner", 1), login("other", 2), login("member", 0)

	space := `{"name":"Room","type":"meeting_room","description":"A room.","capacity":4,"price_per_hour":900}`
	service := `{"name":"Coffee","description":"A cup.","price":200}`
	expect(t, send(handler, http.MethodPost, "/api/branches/1/spaces", owner, space), http.StatusCreated, "")
	expect(t, send(handler, http.MethodPost, "/api/branches/1/services", owner, service), http.StatusCreated, "")

	location, err := time.LoadLocation("America/Mexico_City")
	if err != nil {
		t.Fatal(err)
	}
	tomorrow := time.Now().In(location).AddDate(0, 0, 1).Format(time.DateOnly)
	expect(t, send(handler, http.MethodPost, "/api/bookings", member,
		fmt.Sprintf(`{"space_id":1,"date":%q,"start_hour":10,"hours":1}`, tomorrow)), http.StatusCreated, "")

	// Ni el admin de otro coworking ni un miembro pueden usar estas rutas.
	for _, route := range []struct{ method, path, body string }{
		{http.MethodPost, "/api/branches/1/spaces", space},
		{http.MethodPut, "/api/spaces/1", space},
		{http.MethodDelete, "/api/spaces/1", ""},
		{http.MethodPost, "/api/branches/1/services", service},
		{http.MethodPut, "/api/services/1", service},
		{http.MethodDelete, "/api/services/1", ""},
		{http.MethodDelete, "/api/admin/bookings/1", ""},
	} {
		for _, token := range []string{other, member} {
			expect(t, send(handler, route.method, route.path, token, route.body), http.StatusForbidden, "FORBIDDEN")
		}
		expect(t, send(handler, route.method, route.path, "", route.body), http.StatusUnauthorized, "UNAUTHORIZED")
	}
	expect(t, send(handler, http.MethodGet, "/api/admin/bookings", member, ""), http.StatusForbidden, "FORBIDDEN")

	// Cada admin solo ve las reservas de su coworking.
	for token, want := range map[string]string{owner: `"total":1`, other: `"items":[],"page":1,"page_size":20,"total":0`} {
		list := send(handler, http.MethodGet, "/api/admin/bookings?page=1", token, "")
		expect(t, list, http.StatusOK, "")
		if !strings.Contains(list.Body.String(), want) {
			t.Errorf("list = %s, want %s", list.Body, want)
		}
	}
	expect(t, send(handler, http.MethodGet, "/api/admin/bookings?page=x", owner, ""),
		http.StatusBadRequest, "INVALID_INPUT")

	cancelled := send(handler, http.MethodDelete, "/api/admin/bookings/1", owner, "")
	expect(t, cancelled, http.StatusOK, "")
	seen := send(handler, http.MethodGet, "/api/bookings/1", member, "")
	if !strings.Contains(seen.Body.String(), `"cancelled_by":"admin"`) {
		t.Errorf("member view = %s", seen.Body)
	}

	expect(t, send(handler, http.MethodPut, "/api/spaces/1", owner, space), http.StatusOK, "")
	expect(t, send(handler, http.MethodPut, "/api/services/1", owner, `{"name":"x"}`),
		http.StatusBadRequest, "INVALID_INPUT")
	for _, path := range []string{"/api/spaces/1", "/api/services/1"} {
		expect(t, send(handler, http.MethodDelete, path, owner, ""), http.StatusNoContent, "")
		expect(t, send(handler, http.MethodDelete, path, owner, ""), http.StatusNotFound, "NOT_FOUND")
	}
	// Desactivar el espacio no borra la reserva.
	expect(t, send(handler, http.MethodGet, "/api/spaces/1", "", ""), http.StatusNotFound, "NOT_FOUND")
	expect(t, send(handler, http.MethodGet, "/api/bookings/1", member, ""), http.StatusOK, "")
}
