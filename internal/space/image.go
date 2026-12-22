package space

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io/fs"
	"log/slog"
	"path/filepath"

	"nidos/internal/auth"
	"nidos/internal/platform/storage"
)

const (
	// MaxImageSize es el peso máximo de una foto: 2 MB.
	MaxImageSize = 2 << 20
	// maxImageSide limita el ancho y el alto: un archivo pequeño puede ocupar
	// muchísima memoria al abrirlo.
	maxImageSide = 4096
	jpegQuality  = 90
	// maxSwapAttempts limita los reintentos si dos admins suben a la vez.
	maxSwapAttempts = 3
)

// ImageStore guarda los archivos de las fotos.
type ImageStore interface {
	Save(data []byte, extension string) (name string, err error)
	Open(name string) (storage.File, error)
	Remove(name string) error
}

// cleanImage comprueba que data sea un JPEG o PNG válido y lo vuelve a
// codificar, lo que elimina metadatos como la ubicación GPS.
func cleanImage(data []byte) ([]byte, string, error) {
	if len(data) > MaxImageSize {
		return nil, "", ErrImageTooLarge
	}

	// El tipo y las dimensiones se leen del contenido, no del nombre.
	config, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || (format != "jpeg" && format != "png") ||
		config.Width > maxImageSide || config.Height > maxImageSide {
		return nil, "", ErrInvalidImage
	}
	picture, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, "", ErrInvalidImage
	}

	var output bytes.Buffer
	extension := ".png"
	if format == "jpeg" {
		extension = ".jpg"
		err = jpeg.Encode(&output, picture, &jpeg.Options{Quality: jpegQuality})
	} else {
		err = png.Encode(&output, picture)
	}
	if err != nil {
		return nil, "", fmt.Errorf("encode image: %w", err)
	}
	return output.Bytes(), extension, nil
}

// SetImage pone o reemplaza la foto de un espacio.
func (s *Service) SetImage(ctx context.Context, user auth.User, id int64, data []byte) (Space, error) {
	space, err := s.managed(ctx, user, id)
	if err != nil {
		return Space{}, err
	}
	clean, extension, err := cleanImage(data)
	if err != nil {
		return Space{}, err
	}
	name, err := s.images.Save(clean, extension)
	if err != nil {
		return Space{}, err
	}

	previous, err := s.swapImage(ctx, space, name)
	if err != nil {
		s.removeImage(name)
		return Space{}, err
	}
	if previous != "" {
		s.removeImage(previous)
	}
	space.ImageFile = name
	return withImageURL(space), nil
}

// swapImage cambia el archivo del espacio y devuelve el que reemplazó.
func (s *Service) swapImage(ctx context.Context, space Space, name string) (string, error) {
	for range maxSwapAttempts {
		swapped, err := s.repository.SwapImage(ctx, space.ID, space.ImageFile, name)
		if err != nil || swapped {
			return space.ImageFile, err
		}
		// Otra subida se adelantó, o el espacio se desactivó.
		if space, err = s.repository.GetActive(ctx, space.ID); err != nil {
			return "", err
		}
	}
	return "", errors.New("image changed too many times")
}

// removeImage borra un archivo que ya no se usa. Si falla, la operación
// principal ya está hecha: solo se registra.
func (s *Service) removeImage(name string) {
	if err := s.images.Remove(name); err != nil {
		slog.Error("remove image", "file", name, "error", err)
	}
}

// Image abre la foto de un espacio activo. Quien la recibe debe cerrarla.
func (s *Service) Image(ctx context.Context, id int64) (storage.File, string, error) {
	space, err := s.repository.GetActive(ctx, id)
	if err != nil {
		return nil, "", err
	}
	if space.ImageFile == "" {
		return nil, "", ErrNotFound
	}
	file, err := s.images.Open(space.ImageFile)
	if errors.Is(err, fs.ErrNotExist) {
		slog.Error("image file is missing", "file", space.ImageFile)
		return nil, "", ErrNotFound
	}
	if err != nil {
		return nil, "", err
	}
	contentType := "image/png"
	if filepath.Ext(space.ImageFile) == ".jpg" {
		contentType = "image/jpeg"
	}
	return file, contentType, nil
}

// withImageURL añade la dirección de la foto. El parámetro v cambia con cada
// foto para que el navegador no muestre la anterior.
func withImageURL(space Space) Space {
	if space.ImageFile != "" {
		space.ImageURL = fmt.Sprintf("/api/spaces/%d/image?v=%.8s", space.ID, space.ImageFile)
	}
	return space
}
