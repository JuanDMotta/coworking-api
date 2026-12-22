package space

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/binary"
	"errors"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"testing"

	"nidos/internal/platform/database/dbtest"
)

func encodePNG(t *testing.T, width, height int) []byte {
	t.Helper()
	var buffer bytes.Buffer
	if err := png.Encode(&buffer, image.NewRGBA(image.Rect(0, 0, width, height))); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

// jpegWithMetadata crea un JPEG con un bloque EXIF que contiene secret.
func jpegWithMetadata(t *testing.T, secret string) []byte {
	t.Helper()
	var buffer bytes.Buffer
	if err := jpeg.Encode(&buffer, image.NewRGBA(image.Rect(0, 0, 8, 8)), nil); err != nil {
		t.Fatal(err)
	}
	payload := []byte("Exif\x00\x00" + secret)
	// Segmento APP1: marcador, longitud (que se cuenta a sí misma) y datos.
	segment := binary.BigEndian.AppendUint16([]byte{0xFF, 0xE1}, uint16(len(payload)+2))
	segment = append(segment, payload...)
	original := buffer.Bytes()
	return append(append(append([]byte{}, original[:2]...), segment...), original[2:]...)
}

func TestCleanImage(t *testing.T) {
	var gifData bytes.Buffer
	if err := gif.Encode(&gifData, image.NewRGBA(image.Rect(0, 0, 2, 2)), nil); err != nil {
		t.Fatal(err)
	}
	valid := encodePNG(t, 4096, 1)

	for name, test := range map[string]struct {
		data    []byte
		wantExt string
		wantErr error
	}{
		"png":        {valid, ".png", nil},
		"jpeg":       {jpegWithMetadata(t, "x"), ".jpg", nil},
		"too wide":   {encodePNG(t, 4097, 1), "", ErrInvalidImage},
		"too tall":   {encodePNG(t, 1, 4097), "", ErrInvalidImage},
		"gif":        {gifData.Bytes(), "", ErrInvalidImage},
		"text":       {[]byte("not an image"), "", ErrInvalidImage},
		"truncated":  {valid[:len(valid)/2], "", ErrInvalidImage},
		"over 2 MB":  {make([]byte, MaxImageSize+1), "", ErrImageTooLarge},
		"empty file": {nil, "", ErrInvalidImage},
	} {
		_, extension, err := cleanImage(test.data)
		if !errors.Is(err, test.wantErr) || extension != test.wantExt {
			t.Errorf("%s: extension = %q, error = %v", name, extension, err)
		}
	}
}

func TestCleanImageRemovesMetadata(t *testing.T) {
	original := jpegWithMetadata(t, "SECRET-LOCATION")

	clean, _, err := cleanImage(original)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(clean, []byte("SECRET-LOCATION")) {
		t.Error("metadata was not removed")
	}
}

func TestSQLRepositorySwapImage(t *testing.T) {
	dbtest.Run(t, func(t *testing.T, db *sql.DB) {
		for _, query := range []string{
			"INSERT INTO coworkings (id, name) VALUES (1, 'First')",
			`INSERT INTO branches (id, coworking_id, name, address, timezone, opening_hour, closing_hour)
				VALUES (10, 1, 'Downtown', '100 Main St', 'America/Mexico_City', 8, 20)`,
			`INSERT INTO spaces (id, branch_id, name, type, description, capacity, price_per_hour)
				VALUES (1, 10, 'A', 'desk', 'x', 1, 100)`,
		} {
			if _, err := db.Exec(query); err != nil {
				t.Fatal(err)
			}
		}
		ctx := context.Background()
		repository := NewSQLRepository(db)

		for _, test := range []struct {
			previous, name string
			want           bool
		}{
			{"", "a.png", true},
			{"", "b.png", false}, // el anterior ya no es el que se leyó
			{"a.png", "b.png", true},
		} {
			got, err := repository.SwapImage(ctx, 1, test.previous, test.name)
			if err != nil || got != test.want {
				t.Errorf("SwapImage(%q, %q) = %v, %v", test.previous, test.name, got, err)
			}
		}
		if space, err := repository.GetActive(ctx, 1); err != nil || space.ImageFile != "b.png" {
			t.Errorf("GetActive() = %+v, %v", space, err)
		}
	})
}
