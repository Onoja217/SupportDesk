package config

import (
	"errors"
	"os"
	"strings"
)

type Config struct {
	Environment   string
	HTTPAddr      string
	DatabaseURL   string
	JWTSigningKey string
}

func Load() (Config, error) {
	cfg := Config{
		Environment:   valueOrDefault("APP_ENV", "development"),
		HTTPAddr:      valueOrDefault("HTTP_ADDR", ":8080"),
		DatabaseURL:   strings.TrimSpace(os.Getenv("DATABASE_URL")),
		JWTSigningKey: strings.TrimSpace(os.Getenv("JWT_SIGNING_KEY")),
	}
	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}
	if len(cfg.JWTSigningKey) < 32 {
		return Config{}, errors.New("JWT_SIGNING_KEY must contain at least 32 characters")
	}
	return cfg, nil
}

func valueOrDefault(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}
