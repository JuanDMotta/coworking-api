package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"nidos/internal/coworking"
	"nidos/internal/platform/config"
	"nidos/internal/platform/database/dbtest"
	"nidos/internal/space"
)

// get hace una petición a la API, comprueba el estado y decodifica la respuesta.
func get(t *testing.T, handler http.Handler, path string, wantStatus int, target any) {
	t.Helper()

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))

	if response.Code != wantStatus {
		t.Fatalf("GET %s: status = %d, want %d (body %s)", path, response.Code, wantStatus, response.Body)
	}
	if target != nil {
		if err := json.Unmarshal(response.Body.Bytes(), target); err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
	}
}

func TestBrowseFromCoworkingToSpace(t *testing.T) {
	db := dbtest.NewSQLite(t)
	for _, query := range []string{
		"INSERT INTO coworkings (name) VALUES ('Takuba Cafe')",
		`INSERT INTO branches (coworking_id, name, address, timezone, opening_hour, closing_hour)
			VALUES (1, 'Downtown', '100 Main St', 'America/Mexico_City', 8, 20)`,
		`INSERT INTO spaces (branch_id, name, type, description, capacity, price_per_hour)
			VALUES (1, 'Hot desk', 'desk', 'A desk.', 1, 300)`,
	} {
		if _, err := db.Exec(query); err != nil {
			t.Fatal(err)
		}
	}
	handler := newHandler(db, config.Config{DBDriver: config.DriverSQLite})

	var coworkings []coworking.Coworking
	get(t, handler, "/api/coworkings", http.StatusOK, &coworkings)

	var branches []coworking.Branch
	get(t, handler, fmt.Sprintf("/api/coworkings/%d/branches", coworkings[0].ID), http.StatusOK, &branches)

	var spaces []space.Space
	get(t, handler, fmt.Sprintf("/api/branches/%d/spaces", branches[0].ID), http.StatusOK, &spaces)

	var detail space.Space
	get(t, handler, fmt.Sprintf("/api/spaces/%d", spaces[0].ID), http.StatusOK, &detail)
	if detail.Name != "Hot desk" || detail.PricePerHour != 300 {
		t.Errorf("space = %+v", detail)
	}

	get(t, handler, "/api/coworkings/99/branches", http.StatusNotFound, nil)
	get(t, handler, "/api/branches/99/spaces", http.StatusNotFound, nil)
	get(t, handler, "/api/spaces/99", http.StatusNotFound, nil)
	get(t, handler, "/api/spaces/abc", http.StatusBadRequest, nil)
}
