// Package config loads runtime configuration from environment variables.
package config

import (
	"log"
	"os"
	"strconv"
	"time"
)

type Config struct {
	DatabaseURL     string
	HTTPAddr        string
	AdminAPIKey     string
	PepperLookup    []byte
	PepperHash      []byte
	SealSecret      string // turned into a 32-byte AES key by the codes package
	RateLimitMax    int
	RateLimitWindow time.Duration
}

// Load reads configuration from the environment, applying development-only
// defaults for secrets and warning loudly when they are used.
func Load() Config {
	cfg := Config{
		DatabaseURL:     env("DATABASE_URL", "postgres://accesscode:accesscode@127.0.0.1:5432/accesscode?sslmode=disable"),
		HTTPAddr:        env("HTTP_ADDR", ":8080"),
		AdminAPIKey:     secret("ADMIN_API_KEY", "dev-admin-key"),
		PepperLookup:    []byte(secret("CODE_PEPPER_LOOKUP", "dev-lookup-pepper")),
		PepperHash:      []byte(secret("CODE_PEPPER_HASH", "dev-hash-pepper")),
		SealSecret:      secret("CODE_SEAL_KEY", "dev-seal-key"),
		RateLimitMax:    envInt("RATE_LIMIT_MAX", 5),
		RateLimitWindow: envDuration("RATE_LIMIT_WINDOW", 10*time.Minute),
	}
	return cfg
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func secret(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	log.Printf("WARNING: %s not set; using insecure development default. Do NOT use in production.", key)
	return def
}

func envInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}

func envDuration(key string, def time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return def
}
