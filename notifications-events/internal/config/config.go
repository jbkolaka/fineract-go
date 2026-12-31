package config

import (
	"errors"
	"os"
	"strings"
)

type Config struct {
	ListenAddr    string
	DatabaseURL   string
	TokenSecret   string
	ContentRoot   string
	EventBroker   string
	WebhookURL    string
	WebhookSecret string
}

func Load() (Config, error) {
	secret := firstEnv("IDENTITY_ACCESS_JWT_SECRET", "IDENTITY_JWT_SECRET", "JWT_SECRET")
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}
	contentRoot := strings.TrimSpace(os.Getenv("CONTENT_STORE_DIR"))
	if contentRoot == "" {
		contentRoot = "./data/documents"
	}
	broker := strings.TrimSpace(os.Getenv("EVENT_BROKER_TYPE"))
	if broker == "" {
		broker = "noop"
	}
	cfg := Config{
		ListenAddr:    addr,
		DatabaseURL:   strings.TrimSpace(os.Getenv("DATABASE_URL")),
		TokenSecret:   secret,
		ContentRoot:   contentRoot,
		EventBroker:   broker,
		WebhookURL:    strings.TrimSpace(os.Getenv("EVENT_WEBHOOK_URL")),
		WebhookSecret: os.Getenv("EVENT_WEBHOOK_SECRET"),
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
