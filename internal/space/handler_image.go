package space

import (
	"errors"
	"io"
	"net/http"
	"time"

	"nidos/internal/auth"
	"nidos/internal/platform/httpx"
)

// maxUploadSize admite la foto más las cabeceras del formulario.
const maxUploadSize = MaxImageSize + 64<<10

func (h *Handler) setImage(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	data, err := readImage(w, r)
	if err != nil {
		writeError(w, r, err)
		return
	}
	user, _ := auth.UserFromContext(r.Context())
	space, err := h.service.SetImage(r.Context(), user, id, data)
	respond(w, r, space, err)
}

// readImage lee el campo "image" de un formulario multipart.
func readImage(w http.ResponseWriter, r *http.Request) ([]byte, error) {
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize)
	// Cabe entero en memoria, así que no se crean archivos temporales.
	if err := r.ParseMultipartForm(maxUploadSize); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return nil, ErrImageTooLarge
		}
		return nil, ErrInvalidInput
	}
	defer r.MultipartForm.RemoveAll()

	file, _, err := r.FormFile("image")
	if err != nil {
		return nil, ErrInvalidInput
	}
	defer file.Close()
	// El service rechaza lo que pase del máximo.
	return io.ReadAll(io.LimitReader(file, MaxImageSize+1))
}

func (h *Handler) image(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	file, contentType, err := h.service.Image(r.Context(), id)
	if err != nil {
		writeError(w, r, err)
		return
	}
	defer file.Close()

	w.Header().Set("Content-Type", contentType)
	// El navegador no debe adivinar otro tipo de contenido.
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeContent(w, r, "", time.Time{}, file)
}
