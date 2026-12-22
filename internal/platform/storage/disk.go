// Package storage guarda archivos en una carpeta del disco.
package storage

import (
	"crypto/rand"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
)

// generatedName reconoce los nombres que crea Save.
var generatedName = regexp.MustCompile(`^[A-Z2-7]{26}\.(jpg|png)$`)

// File es un archivo abierto para leer.
type File interface {
	io.ReadSeekCloser
}

// Disk guarda archivos en una carpeta.
type Disk struct {
	dir string
}

// NewDisk crea el almacén de la carpeta indicada.
func NewDisk(dir string) *Disk {
	return &Disk{dir: dir}
}

// Ensure crea la carpeta si no existe.
func (d *Disk) Ensure() error {
	return os.MkdirAll(d.dir, 0o755)
}

// Save guarda data con un nombre aleatorio y la extensión indicada.
func (d *Disk) Save(data []byte, extension string) (string, error) {
	if err := d.Ensure(); err != nil {
		return "", err
	}
	name := rand.Text() + extension
	if err := os.WriteFile(d.path(name), data, 0o644); err != nil {
		// No se deja un archivo a medias.
		os.Remove(d.path(name))
		return "", err
	}
	return name, nil
}

// Open abre un archivo. Si no existe, el error cumple fs.ErrNotExist.
func (d *Disk) Open(name string) (File, error) {
	return os.Open(d.path(name))
}

// Remove borra un archivo. Que ya no exista no es un error.
func (d *Disk) Remove(name string) error {
	err := os.Remove(d.path(name))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

// Clear borra los archivos creados por Save. No toca ningún otro, por si la
// carpeta configurada contiene algo más.
func (d *Disk) Clear() error {
	entries, err := os.ReadDir(d.dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if entry.Type().IsRegular() && generatedName.MatchString(entry.Name()) {
			if err := d.Remove(entry.Name()); err != nil {
				return err
			}
		}
	}
	return nil
}

// path impide salir de la carpeta aunque el nombre traiga rutas.
func (d *Disk) path(name string) string {
	return filepath.Join(d.dir, filepath.Base(name))
}
