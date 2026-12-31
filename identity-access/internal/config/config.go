package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	ListenAddr             string
	DatabaseURL            string
	TokenSecret            string
	AccessTokenTTL         time.Duration
	MaxLoginRetries        int
	ForceResetOnFirstLogin bool
}

func Load() (Config, error) {
	secret := firstEnv("IDENTITY_ACCESS_JWT_SECRET", "IDENTITY_JWT_SECRET", "JWT_SECRET")
	cfg := Config{
		ListenAddr:             env("ADDR", ":8080"),
		DatabaseURL:            os.Getenv("DATABASE_URL"),
		TokenSecret:            secret,
		AccessTokenTTL:         duration("ACCESS_TOKEN_TTL", time.Hour),
		MaxLoginRetries:        intOr("MAX_LOGIN_RETRY_ATTEMPTS", 0),
		ForceResetOnFirstLogin: boolOr("FORCE_PASSWORD_RESET_ON_FIRST_LOGIN", false),
	}
	if cfg.DatabaseURL == "" {
		return cfg, errors.New("DATABASE_URL is required")
	}
	if len(cfg.TokenSecret) < 32 {
		return cfg, errors.New("IDENTITY_ACCESS_JWT_SECRET must be at least 32 bytes")
	}
	if cfg.AccessTokenTTL <= 0 {
		return cfg, errors.New("ACCESS_TOKEN_TTL must be positive")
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

func duration(key string, fallback time.Duration) time.Duration {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return fallback
	}
	return d
}

func intOr(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}

func boolOr(key string, fallback bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}
	return b
}

func (c Config) String() string {
	return fmt.Sprintf("addr=%s token_ttl=%s", c.ListenAddr, c.AccessTokenTTL)
}
