package config

import (
	"errors"
	"fmt"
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
	cfg := Config{
		ListenAddr:  env("ADDR", ":8080"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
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

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func firstEnv(keys ...string) string {
	for _, k := range keys {
		if v := strings.TrimSpace(os.Getenv(k)); v != "" {
			return v
		}
	}
	return ""
}

func (c Config) String() string {
	return fmt.Sprintf("addr=%s", c.ListenAddr)
}
