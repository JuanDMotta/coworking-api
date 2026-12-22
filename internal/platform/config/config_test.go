package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// clearEnv deja vacías las variables de configuración durante la prueba.
func clearEnv(t *testing.T) {
	t.Helper()
	for _, key := range []string{"HTTP_PORT", "DB_DRIVER", "SQLITE_PATH", "DATABASE_URL", "CORS_ALLOWED_ORIGIN", "JWT_SECRET", "SEED_PASSWORD", "PUBLIC_WEB_URL", "UPLOADS_DIR"} {
		t.Setenv(key, "")
	}
}

func TestLoadDefaults(t *testing.T) {
	clearEnv(t)

	got, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	want := Config{
		HTTPPort:          "8080",
		DBDriver:          DriverSQLite,
		SQLitePath:        "nidos.db",
		CORSAllowedOrigin: "http://localhost:5173",
		PublicWebURL:      "http://localhost:5173",
		UploadsDir:        "uploads",
	}
	if got != want {
		t.Errorf("Load() = %+v, want %+v", got, want)
	}
}

func TestLoadRejectsInvalidValues(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
	}{
		{"unknown driver", map[string]string{"DB_DRIVER": "mysql"}},
		{"postgres without url", map[string]string{"DB_DRIVER": "postgres"}},
		{"port is not a number", map[string]string{"HTTP_PORT": "abc"}},
		{"port out of range", map[string]string{"HTTP_PORT": "70000"}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			clearEnv(t)
			for key, value := range test.env {
				t.Setenv(key, value)
			}

			if _, err := Load(); err == nil {
				t.Error("Load() error = nil, want an error")
			}
		})
	}
}

func TestLoadDotEnv(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	content := "# comment\n\nNIDOS_TEST_NEW=\"from file\"\nNIDOS_TEST_SET=from file\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	// t.Setenv restaura el valor original; Unsetenv simula que no existe.
	t.Setenv("NIDOS_TEST_NEW", "")
	os.Unsetenv("NIDOS_TEST_NEW")
	t.Setenv("NIDOS_TEST_SET", "from environment")

	if err := LoadDotEnv(path); err != nil {
		t.Fatalf("LoadDotEnv() error = %v", err)
	}
	if got := os.Getenv("NIDOS_TEST_NEW"); got != "from file" {
		t.Errorf("new variable = %q, want %q", got, "from file")
	}
	if got := os.Getenv("NIDOS_TEST_SET"); got != "from environment" {
		t.Errorf("existing variable = %q, want %q", got, "from environment")
	}
}

func TestLoadDotEnvMissingFile(t *testing.T) {
	if err := LoadDotEnv(filepath.Join(t.TempDir(), ".env")); err != nil {
		t.Errorf("LoadDotEnv() error = %v, want nil", err)
	}
}

func TestValidateJWTSecret(t *testing.T) {
	for length, wantErr := range map[int]bool{0: true, 31: true, 32: false} {
		cfg := Config{JWTSecret: strings.Repeat("a", length)}
		if err := cfg.ValidateJWTSecret(); (err != nil) != wantErr {
			t.Errorf("secret of %d: error = %v", length, err)
		}
	}
}
