// Package config loads fleet-registry process configuration.
package config

import (
	"fmt"
	"os"
	"strings"
	"time"
)

const defaultDatabaseURL = "postgres://fleetos:fleetos-local-only@postgres:5432/fleetos?sslmode=disable"

// Config contains all fleet-registry process configuration.
type Config struct {
	DatabaseURL      string
	GRPCAddress      string
	HTTPAddress      string
	HeartbeatTimeout time.Duration
}

// Load reads configuration from the environment and validates required values.
func Load() (Config, error) {
	cfg := Config{
		DatabaseURL:      env("DATABASE_URL", defaultDatabaseURL),
		GRPCAddress:      env("GRPC_ADDRESS", ":9090"),
		HTTPAddress:      env("HTTP_ADDRESS", ":8080"),
		HeartbeatTimeout: 15 * time.Second,
	}
	if cfg.DatabaseURL == "" || cfg.GRPCAddress == "" || cfg.HTTPAddress == "" {
		return Config{}, fmt.Errorf("database URL, gRPC address, and HTTP address must be non-empty")
	}
	return cfg, nil
}

func env(name, fallback string) string {
	value, ok := os.LookupEnv(name)
	if !ok {
		return fallback
	}
	return strings.TrimSpace(value)
}
