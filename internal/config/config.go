package config

import (
	"log/slog"
	"os"
)

type Config struct {
	Port             string
	DatabasePath     string
	Env              string
	AuthUsername     string
	AuthPasswordHash string
}

func Load() *Config {
	loadDotEnv()

	cfg := &Config{
		Port:             getEnv("PORT", "8080"),
		DatabasePath:     getEnv("DATABASE_PATH", "calendario.db"),
		Env:              getEnv("ENV", "development"),
		AuthUsername:     getEnv("AUTH_USERNAME", "admin"),
		AuthPasswordHash: getEnv("AUTH_PASSWORD_HASH", ""),
	}
	if cfg.AuthPasswordHash == "" {
		slog.Warn("AUTH_PASSWORD_HASH is not set — login will always fail until it is configured")
	}
	return cfg
}

func (c *Config) IsDevelopment() bool {
	return c.Env == "development"
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
