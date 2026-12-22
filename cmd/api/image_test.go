package main

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"nidos/internal/auth"
	"nidos/internal/platform/config"
	"nidos/internal/platform/database/dbtest"
)

// upload envía data como el campo de un formulario.
func upload(t *testing.T, handler http.Handler, token, field string, data []byte) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	part, err := form.CreateFormFile(field, "photo.png")
	if err != nil {
		t.Fatal(err)
	}
	part.Write(data)
	form.Close()

	request := httptest.NewRequest(http.MethodPut, "/api/spaces/1/image", &body)
	request.Header.Set("Content-Type", form.FormDataContentType())
	request.Header.Set("Authorization", "Bearer "+token)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}

func TestImageFlow(t *testing.T) {
	db := dbtest.NewSQLite(t)
	for _, query := range []string{
		"INSERT INTO coworkings (name) VALUES ('First'), ('Second')",
		`INSERT INTO branches (coworking_id, name, address, timezone, opening_hour, closing_hour)
			VALUES (1, 'Downtown', '100 Main St', 'America/Mexico_City', 8, 20)`,
		`INSERT INTO spaces (branch_id, name, type, description, capacity, price_per_hour)
			VALUES (1, 'Room', 'meeting_room', 'A room.', 6, 1000)`,
	} {
		if _, err := db.Exec(query); err != nil {
			t.Fatal(err)
		}
	}
	uploads := t.TempDir()
	handler := newHandler(db, config.Config{
		DBDriver:   config.DriverSQLite,
		JWTSecret:  "test-secret-with-at-least-32-chars",
		UploadsDir: uploads,
	})

	tokens := []string{}
	for coworkingID, name := range map[int]string{1: "owner", 2: "other"} {
		email := name + "@nidos.test"
		send(handler, http.MethodPost, "/api/auth/register", "",
			`{"name":"x","email":"`+email+`","password":"password1"}`)
		if _, err := db.Exec("UPDATE users SET role = 'admin', coworking_id = $1 WHERE email = $2",
			coworkingID, email); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"owner", "other"} {
		response := send(handler, http.MethodPost, "/api/auth/login", "",
			`{"email":"`+name+`@nidos.test","password":"password1"}`)
		var session auth.Session
		if err := json.Unmarshal(response.Body.Bytes(), &session); err != nil {
			t.Fatal(err)
		}
		tokens = append(tokens, session.Token)
	}
	owner, other := tokens[0], tokens[1]

	var picture bytes.Buffer
	if err := png.Encode(&picture, image.NewRGBA(image.Rect(0, 0, 4, 4))); err != nil {
		t.Fatal(err)
	}

	expect(t, send(handler, http.MethodGet, "/api/spaces/1/image", "", ""), http.StatusNotFound, "NOT_FOUND")
	expect(t, upload(t, handler, other, "image", picture.Bytes()), http.StatusForbidden, "FORBIDDEN")
	expect(t, upload(t, handler, owner, "photo", picture.Bytes()), http.StatusBadRequest, "INVALID_INPUT")
	expect(t, upload(t, handler, owner, "image", []byte("hello")), http.StatusBadRequest, "INVALID_IMAGE")
	expect(t, upload(t, handler, owner, "image", make([]byte, 2<<20+1)),
		http.StatusRequestEntityTooLarge, "IMAGE_TOO_LARGE")
	expect(t, upload(t, handler, owner, "image", make([]byte, 3<<20)),
		http.StatusRequestEntityTooLarge, "IMAGE_TOO_LARGE")

	imageURL := func() string {
		t.Helper()
		response := upload(t, handler, owner, "image", picture.Bytes())
		expect(t, response, http.StatusOK, "")
		var space struct {
			ImageURL string `json:"image_url"`
		}
		if err := json.Unmarshal(response.Body.Bytes(), &space); err != nil || space.ImageURL == "" {
			t.Fatalf("body = %s", response.Body)
		}
		return space.ImageURL
	}
	first := imageURL()

	shown := send(handler, http.MethodGet, first, "", "")
	expect(t, shown, http.StatusOK, "")
	if _, err := png.Decode(shown.Body); err != nil || shown.Header().Get("Content-Type") != "image/png" {
		t.Errorf("image is not a PNG: %v", err)
	}

	if second := imageURL(); second == first {
		t.Error("image_url did not change after replacing the image")
	}
	if files, err := os.ReadDir(uploads); err != nil || len(files) != 1 {
		t.Errorf("files = %d, %v, want only the new one", len(files), err)
	}

	// Editar el espacio conserva la foto.
	edited := send(handler, http.MethodPut, "/api/spaces/1", owner,
		`{"name":"Room","type":"meeting_room","description":"A room.","capacity":4,"price_per_hour":900}`)
	expect(t, edited, http.StatusOK, "")
	if !bytes.Contains(edited.Body.Bytes(), []byte("image_url")) {
		t.Errorf("edited = %s", edited.Body)
	}
}
