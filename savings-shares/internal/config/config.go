package config

import (
	"errors"
	"os"
	"strings"
)

type Config struct {
	ListenAddr  string
	DatabaseURL string
	TokenSecret string
}

func Load() (Config, error) {
	secret := firstEnv("IDENTITY_ACCESS_JWT_SECRET", "IDENTITY_JWT_SECRET", "JWT_SECRET")
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}
	cfg := Config{
		ListenAddr:  addr,
		DatabaseURL: strings.TrimSpace(os.Getenv("DATABASE_URL")),
		TokenSecret: secret,
	}
	if cfg.DatabaseURL == "" {
		return cfg, errors.New("DATABASE_URL is required")
	}
	if len(cfg.TokenSecret) < 32 {
		return cfg, errors.New("IDENTITY_ACCESS_JWT_SECRET must be at least 32 bytes")
	}
	return cfg, nil
}

func firstEnv(keys ...string) string {
	for _, k := range keys {
		if v := strings.TrimSpace(os.Getenv(k)); v != "" {
			return v
		}
	}
	return ""
}
