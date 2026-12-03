package config

import (
	"strings"
	"testing"
)

func setValidEnvironment(t *testing.T) {
	t.Helper()
	t.Setenv("JWT_SIGNING_KEY", strings.Repeat("k", 32))
}

func TestLoadRequiresDatabaseURL(t *testing.T) {
	setValidEnvironment(t)
	t.Setenv("DATABASE_URL", "")
	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), "DATABASE_URL") {
		t.Fatalf("Load() error = %v, want DATABASE_URL required error", err)
	}
}

func TestLoadRequiresStrongSigningKey(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/supportdesk")
	t.Setenv("JWT_SIGNING_KEY", "too-short")
	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), "JWT_SIGNING_KEY") {
		t.Fatalf("Load() error = %v, want signing key error", err)
	}
}

func TestLoadDefaultsAndTrimsValues(t *testing.T) {
	setValidEnvironment(t)
	t.Setenv("APP_ENV", "  test ")
	t.Setenv("HTTP_ADDR", "  127.0.0.1:9090 ")
	t.Setenv("DATABASE_URL", " postgres://localhost/supportdesk ")

	got, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got.Environment != "test" {
		t.Errorf("Environment = %q, want test", got.Environment)
	}
	if got.HTTPAddr != "127.0.0.1:9090" {
		t.Errorf("HTTPAddr = %q, want 127.0.0.1:9090", got.HTTPAddr)
	}
	if got.DatabaseURL != "postgres://localhost/supportdesk" {
		t.Errorf("DatabaseURL = %q, want trimmed URL", got.DatabaseURL)
	}
	if len(got.JWTSigningKey) != 32 {
		t.Errorf("JWTSigningKey length = %d, want 32", len(got.JWTSigningKey))
	}
}

func TestLoadUsesDevelopmentDefaults(t *testing.T) {
	setValidEnvironment(t)
	t.Setenv("APP_ENV", "")
	t.Setenv("HTTP_ADDR", "")
	t.Setenv("DATABASE_URL", "postgres://localhost/supportdesk")

	got, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got.Environment != "development" || got.HTTPAddr != ":8080" {
		t.Fatalf("unexpected defaults: environment=%q address=%q", got.Environment, got.HTTPAddr)
	}
}
