package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"nidos/internal/auth"
	"nidos/internal/platform/config"
	"nidos/internal/platform/database/dbtest"
)

func TestBookingFlow(t *testing.T) {
	db := dbtest.NewSQLite(t)
	for _, query := range []string{
		"INSERT INTO coworkings (name) VALUES ('Takuba Cafe')",
		`INSERT INTO branches (coworking_id, name, address, timezone, opening_hour, closing_hour)
			VALUES (1, 'Downtown', '100 Main St', 'America/Mexico_City', 8, 20)`,
		`INSERT INTO spaces (branch_id, name, type, description, capacity, price_per_hour)
			VALUES (1, 'Meeting room', 'meeting_room', 'A room.', 6, 1000)`,
	} {
		if _, err := db.Exec(query); err != nil {
			t.Fatal(err)
		}
	}
	handler := newHandler(db, config.Config{
		DBDriver:  config.DriverSQLite,
		JWTSecret: "test-secret-with-at-least-32-chars",
	})

	response := send(handler, http.MethodPost, "/api/auth/register", "",
		`{"name":"Ana","email":"ana@nidos.test","password":"password1"}`)
	var session auth.Session
	if err := json.Unmarshal(response.Body.Bytes(), &session); err != nil {
		t.Fatal(err)
	}

	// Mañana siempre es una fecha futura dentro del límite.
	location, err := time.LoadLocation("America/Mexico_City")
	if err != nil {
		t.Fatal(err)
	}
	tomorrow := time.Now().In(location).AddDate(0, 0, 1).Format(time.DateOnly)
	body := fmt.Sprintf(`{"space_id":1,"date":%q,"start_hour":10,"hours":2}`, tomorrow)

	created := send(handler, http.MethodPost, "/api/bookings", session.Token, body)
	expect(t, created, http.StatusCreated, "")
	var booking map[string]any
	if err := json.Unmarshal(created.Body.Bytes(), &booking); err != nil {
		t.Fatal(err)
	}
	if booking["total_price"] != float64(2000) || booking["starts_at"] != tomorrow+"T10:00:00-06:00" {
		t.Errorf("booking = %v", booking)
	}

	expect(t, send(handler, http.MethodPost, "/api/bookings", session.Token, body),
		http.StatusConflict, "SLOT_TAKEN")
	expect(t, send(handler, http.MethodPost, "/api/bookings", "", body),
		http.StatusUnauthorized, "UNAUTHORIZED")

	availability := send(handler, http.MethodGet, "/api/spaces/1/availability?date="+tomorrow, "", "")
	expect(t, availability, http.StatusOK, "")
	var slots []struct {
		Hour      int
		Available bool
	}
	if err := json.Unmarshal(availability.Body.Bytes(), &slots); err != nil {
		t.Fatal(err)
	}
	for _, slot := range slots {
		if want := slot.Hour != 10 && slot.Hour != 11; slot.Available != want {
			t.Errorf("hour %d: available = %v, want %v", slot.Hour, slot.Available, want)
		}
	}
	expect(t, send(handler, http.MethodGet, "/api/spaces/1/availability", "", ""),
		http.StatusBadRequest, "INVALID_INPUT")

	if _, err := db.Exec("UPDATE users SET role = 'admin', coworking_id = 1"); err != nil {
		t.Fatal(err)
	}
	expect(t, send(handler, http.MethodPost, "/api/bookings", session.Token, body),
		http.StatusForbidden, "FORBIDDEN")
}
