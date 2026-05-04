package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

const (
	defaultSessionAuthKey = "dev-auth-key-change-me-now-32-bytes"
	defaultSessionEncKey  = "dev-encryption-key-change-me-123"
)

type Config struct {
	AppEnv                string
	Port                  string
	DatabaseURL           string
	SessionName           string
	SessionAuthKey        string
	SessionEncKey         string
	SessionMaxAge         int
	SessionRememberMaxAge int
}

func Load() (Config, error) {
	cfg := Config{
		AppEnv:                getEnv("APP_ENV", "development"),
		Port:                  getEnv("PORT", "3000"),
		DatabaseURL:           getEnv("DATABASE_URL", "app.db"),
		SessionName:           "todolist_session",
		SessionAuthKey:        getEnv("SESSION_AUTH_KEY", defaultSessionAuthKey),
		SessionEncKey:         getEnv("SESSION_ENC_KEY", defaultSessionEncKey),
		SessionMaxAge:         getEnvAsInt("SESSION_MAX_AGE", 43200),
		SessionRememberMaxAge: getEnvAsInt("SESSION_REMEMBER_MAX_AGE", 2592000),
	}

	if err := cfg.validate(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func (c Config) IsProduction() bool {
	return strings.EqualFold(c.AppEnv, "production")
}

func (c Config) validate() error {
	if len(c.SessionAuthKey) < 32 {
		return fmt.Errorf("SESSION_AUTH_KEY must be at least 32 bytes")
	}

	if len(c.SessionEncKey) != 32 {
		return fmt.Errorf("SESSION_ENC_KEY must be exactly 32 bytes")
	}

	if c.SessionMaxAge <= 0 {
		return fmt.Errorf("SESSION_MAX_AGE must be greater than zero")
	}

	if c.SessionRememberMaxAge <= 0 {
		return fmt.Errorf("SESSION_REMEMBER_MAX_AGE must be greater than zero")
	}

	return nil
}

func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok && strings.TrimSpace(val) != "" {
		return strings.TrimSpace(val)
	}

	return fallback
}

func getEnvAsInt(key string, fallback int) int {
	val := getEnv(key, "")
	if val == "" {
		return fallback
	}

	parsed, err := strconv.Atoi(val)
	if err != nil {
		return fallback
	}

	return parsed
}
