package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func unsetEnv(t *testing.T, key string) {
	t.Helper()
	old, ok := os.LookupEnv(key)
	if err := os.Unsetenv(key); err != nil {
		t.Fatalf("unset %s: %v", key, err)
	}
	t.Cleanup(func() {
		if ok {
			_ = os.Setenv(key, old)
			return
		}
		_ = os.Unsetenv(key)
	})
}

func TestLoadDefaultsPort(t *testing.T) {
	unsetEnv(t, "PORT")
	unsetEnv(t, "DATABASE_URL")
	unsetEnv(t, "JWT_SECRET")
	t.Chdir(t.TempDir())
	t.Setenv("DATABASE_URL", "postgres://localhost/test")
	t.Setenv("JWT_SECRET", "test-secret")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Port != "8080" {
		t.Errorf("Port = %q, want %q", cfg.Port, "8080")
	}
	if cfg.DatabaseURL != "postgres://localhost/test" {
		t.Errorf("DatabaseURL = %q", cfg.DatabaseURL)
	}
	if cfg.JWTSecret != "test-secret" {
		t.Errorf("JWTSecret = %q", cfg.JWTSecret)
	}
}

func TestLoadRequiresDatabaseURL(t *testing.T) {
	unsetEnv(t, "DATABASE_URL")
	t.Chdir(t.TempDir())
	t.Setenv("JWT_SECRET", "test-secret")

	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), "DATABASE_URL") {
		t.Fatalf("Load() error = %v, want DATABASE_URL error", err)
	}
}

func TestLoadRequiresJWTSecret(t *testing.T) {
	unsetEnv(t, "JWT_SECRET")
	t.Chdir(t.TempDir())
	t.Setenv("DATABASE_URL", "postgres://localhost/test")

	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), "JWT_SECRET") {
		t.Fatalf("Load() error = %v, want JWT_SECRET error", err)
	}
}

func TestLoadDotEnvFromFile(t *testing.T) {
	unsetEnv(t, "DATABASE_URL")
	unsetEnv(t, "JWT_SECRET")
	unsetEnv(t, "PORT")

	dir := t.TempDir()
	content := "DATABASE_URL=postgres://from-dotenv/db\nJWT_SECRET=dotenv-secret\nPORT=9090\n"
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte(content), 0o600); err != nil {
		t.Fatalf("write .env: %v", err)
	}

	if !loadDotEnvFrom(dir) {
		t.Fatal("loadDotEnvFrom() = false, want true")
	}
	if got := os.Getenv("DATABASE_URL"); got != "postgres://from-dotenv/db" {
		t.Errorf("DATABASE_URL = %q", got)
	}
	if got := os.Getenv("JWT_SECRET"); got != "dotenv-secret" {
		t.Errorf("JWT_SECRET = %q", got)
	}
	if got := os.Getenv("PORT"); got != "9090" {
		t.Errorf("PORT = %q", got)
	}
}

func TestLoadFindsDotEnvInParent(t *testing.T) {
	unsetEnv(t, "DATABASE_URL")
	unsetEnv(t, "JWT_SECRET")
	unsetEnv(t, "PORT")

	root := t.TempDir()
	nested := filepath.Join(root, "a", "b")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	content := "DATABASE_URL=postgres://parent/db\nJWT_SECRET=parent-secret\n"
	if err := os.WriteFile(filepath.Join(root, ".env"), []byte(content), 0o600); err != nil {
		t.Fatalf("write .env: %v", err)
	}
	t.Chdir(nested)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.DatabaseURL != "postgres://parent/db" {
		t.Errorf("DatabaseURL = %q", cfg.DatabaseURL)
	}
	if cfg.JWTSecret != "parent-secret" {
		t.Errorf("JWTSecret = %q", cfg.JWTSecret)
	}
}

func TestLoadEnvVarsWinOverDotEnv(t *testing.T) {
	unsetEnv(t, "DATABASE_URL")
	unsetEnv(t, "JWT_SECRET")

	dir := t.TempDir()
	content := "DATABASE_URL=postgres://from-dotenv/db\nJWT_SECRET=dotenv-secret\n"
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte(content), 0o600); err != nil {
		t.Fatalf("write .env: %v", err)
	}
	t.Chdir(dir)
	t.Setenv("DATABASE_URL", "postgres://from-env/db")
	t.Setenv("JWT_SECRET", "env-secret")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.DatabaseURL != "postgres://from-env/db" {
		t.Errorf("DatabaseURL = %q, want env value", cfg.DatabaseURL)
	}
	if cfg.JWTSecret != "env-secret" {
		t.Errorf("JWTSecret = %q, want env value", cfg.JWTSecret)
	}
}
