package storage

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestDisk(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "uploads")
	disk := NewDisk(dir)

	if err := disk.Clear(); err != nil {
		t.Fatalf("Clear() without folder: %v", err)
	}

	name, err := disk.Save([]byte("data"), ".png")
	if err != nil {
		t.Fatal(err)
	}
	file, err := disk.Open(name)
	if err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(file)
	file.Close()
	if err != nil || string(data) != "data" {
		t.Errorf("content = %q, %v", data, err)
	}

	other := filepath.Join(dir, "notes.txt")
	if err := os.WriteFile(other, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := disk.Clear(); err != nil {
		t.Fatal(err)
	}
	if _, err := disk.Open(name); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Open() after Clear() error = %v", err)
	}
	if _, err := os.Stat(other); err != nil {
		t.Error("Clear() removed a file it did not create")
	}
	if err := disk.Remove(name); err != nil {
		t.Errorf("Remove() of a missing file: %v", err)
	}
}
