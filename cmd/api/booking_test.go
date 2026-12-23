package main

import (
	"encoding/json"
	"fmt"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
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
		DBDriver:     config.DriverSQLite,
		JWTSecret:    "test-secret-with-at-least-32-chars",
		PublicWebURL: "http://web.test",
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

	// Detalle, QR, cancelación y verificación.
	detail := send(handler, http.MethodGet, "/api/bookings/1", session.Token, "")
	expect(t, detail, http.StatusOK, "")
	var stored struct {
		VerificationURL string `json:"verification_url"`
		SpaceName       string `json:"space_name"`
		BranchID        int64  `json:"branch_id"`
	}
	if err := json.Unmarshal(detail.Body.Bytes(), &stored); err != nil {
		t.Fatal(err)
	}
	code, found := strings.CutPrefix(stored.VerificationURL, "http://web.test/verify/")
	if !found || code == "" || stored.SpaceName != "Meeting room" || stored.BranchID != 1 {
		t.Fatalf("detail = %s", detail.Body)
	}

	qr := send(handler, http.MethodGet, "/api/bookings/1/qr", session.Token, "")
	expect(t, qr, http.StatusOK, "")
	if _, err := png.Decode(qr.Body); err != nil || qr.Header().Get("Content-Type") != "image/png" {
		t.Errorf("qr is not a PNG: %v", err)
	}

	other := send(handler, http.MethodPost, "/api/auth/register", "",
		`{"name":"Luis","email":"luis@nidos.test","password":"password1"}`)
	var otherSession auth.Session
	if err := json.Unmarshal(other.Body.Bytes(), &otherSession); err != nil {
		t.Fatal(err)
	}
	for _, route := range []struct{ method, path string }{
		{http.MethodGet, "/api/bookings/1"},
		{http.MethodGet, "/api/bookings/1/qr"},
		{http.MethodDelete, "/api/bookings/1"},
	} {
		expect(t, send(handler, route.method, route.path, otherSession.Token, ""), http.StatusForbidden, "FORBIDDEN")
		expect(t, send(handler, route.method, route.path, "", ""), http.StatusUnauthorized, "UNAUTHORIZED")
	}

	expect(t, send(handler, http.MethodDelete, "/api/bookings/1", session.Token, ""), http.StatusOK, "")
	expect(t, send(handler, http.MethodDelete, "/api/bookings/1", session.Token, ""),
		http.StatusConflict, "ALREADY_CANCELLED")

	verification := send(handler, http.MethodGet, "/api/verifications/"+code, "", "")
	expect(t, verification, http.StatusOK, "")
	public := verification.Body.String()
	if !strings.Contains(public, `"status":"cancelled"`) || strings.Contains(public, "Ana") ||
		strings.Contains(public, "price") {
		t.Errorf("verification = %s", public)
	}
	expect(t, send(handler, http.MethodGet, "/api/verifications/unknown", "", ""), http.StatusNotFound, "NOT_FOUND")

	list := send(handler, http.MethodGet, "/api/bookings", session.Token, "")
	expect(t, list, http.StatusOK, "")
	if body := list.Body.String(); !strings.Contains(body, `"status":"cancelled"`) || strings.Contains(body, "verification_url") {
		t.Errorf("list = %s", body)
	}

	if _, err := db.Exec("UPDATE users SET role = 'admin', coworking_id = 1"); err != nil {
		t.Fatal(err)
	}
	expect(t, send(handler, http.MethodPost, "/api/bookings", session.Token, body),
		http.StatusForbidden, "FORBIDDEN")
}

func TestBookingServicesFlow(t *testing.T) {
	db := dbtest.NewSQLite(t)
	for _, query := range []string{
		"INSERT INTO coworkings (name) VALUES ('Takuba Cafe')",
		`INSERT INTO branches (coworking_id, name, address, timezone, opening_hour, closing_hour)
			VALUES (1, 'Downtown', '100 Main St', 'America/Mexico_City', 8, 20),
			       (1, 'North', '200 North Ave', 'America/Mexico_City', 8, 20)`,
		`INSERT INTO spaces (branch_id, name, type, description, capacity, price_per_hour)
			VALUES (1, 'Meeting room', 'meeting_room', 'A room.', 6, 1000)`,
		`INSERT INTO services (branch_id, name, description, price)
			VALUES (1, 'Coffee', 'A cup.', 200), (2, 'Parking', 'A spot.', 800)`,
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

	services := send(handler, http.MethodGet, "/api/branches/1/services", "", "")
	expect(t, services, http.StatusOK, "")
	if body := services.Body.String(); !strings.Contains(body, "Coffee") || strings.Contains(body, "Parking") {
		t.Errorf("services = %s", body)
	}
	expect(t, send(handler, http.MethodGet, "/api/branches/99/services", "", ""), http.StatusNotFound, "NOT_FOUND")

	location, err := time.LoadLocation("America/Mexico_City")
	if err != nil {
		t.Fatal(err)
	}
	tomorrow := time.Now().In(location).AddDate(0, 0, 1).Format(time.DateOnly)
	book := func(serviceID int) string {
		return fmt.Sprintf(`{"space_id":1,"date":%q,"start_hour":10,"hours":1,"services":[{"service_id":%d,"quantity":3}]}`,
			tomorrow, serviceID)
	}

	expect(t, send(handler, http.MethodPost, "/api/bookings", session.Token, book(2)),
		http.StatusBadRequest, "SERVICE_NOT_IN_BRANCH")

	// El total refleja los servicios al crear, cambiar y consultar.
	total := func(response *httptest.ResponseRecorder, status int, want int64) {
		t.Helper()
		expect(t, response, status, "")
		var got struct {
			TotalPrice int64 `json:"total_price"`
		}
		if err := json.Unmarshal(response.Body.Bytes(), &got); err != nil || got.TotalPrice != want {
			t.Errorf("total_price = %d, want %d (%v)", got.TotalPrice, want, err)
		}
	}
	total(send(handler, http.MethodPost, "/api/bookings", session.Token, book(1)), http.StatusCreated, 1600)
	total(send(handler, http.MethodPut, "/api/bookings/1/services", session.Token,
		`{"services":[{"service_id":1,"quantity":5}]}`), http.StatusOK, 2000)
	total(send(handler, http.MethodGet, "/api/bookings/1", session.Token, ""), http.StatusOK, 2000)

	expect(t, send(handler, http.MethodPut, "/api/bookings/1/services", session.Token, `{}`),
		http.StatusBadRequest, "INVALID_INPUT")
	total(send(handler, http.MethodPut, "/api/bookings/1/services", session.Token, `{"services":[]}`),
		http.StatusOK, 1000)
}
