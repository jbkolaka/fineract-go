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
	BatchRoutes map[string]string
}

func Load() (Config, error) {
	secret := firstEnv("IDENTITY_ACCESS_JWT_SECRET", "IDENTITY_JWT_SECRET", "JWT_SECRET")
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}
	routes := map[string]string{}
	for resource, envKey := range map[string]string{
		"clients":              "BATCH_ROUTE_CLIENTS",
		"offices":              "BATCH_ROUTE_OFFICES",
		"loans":                "BATCH_ROUTE_LOANS",
		"savingsaccounts":      "BATCH_ROUTE_SAVINGS",
		"accounttransfers":     "BATCH_ROUTE_ACCOUNTTRANSFERS",
		"journalentries":       "BATCH_ROUTE_ACCOUNTING",
		"charges":              "BATCH_ROUTE_CHARGES",
	} {
		if v := strings.TrimSpace(os.Getenv(envKey)); v != "" {
			routes[resource] = v
		}
	}
	cfg := Config{
		ListenAddr:  addr,
		DatabaseURL: strings.TrimSpace(os.Getenv("DATABASE_URL")),
		TokenSecret: secret,
		BatchRoutes: routes,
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
