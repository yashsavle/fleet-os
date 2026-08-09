// Package config loads mission-scheduler process configuration.
package config

import (
	"fmt"
	"os"
	"strings"
)

// Config contains scheduler configuration.
type Config struct{ DatabaseURL, GRPCAddress, HTTPAddress string }

// Load reads configuration from environment variables.
func Load() (Config, error) {
	cfg := Config{value("DATABASE_URL", "postgres://fleetos:fleetos-local-only@postgres:5432/fleetos?sslmode=disable"), value("GRPC_ADDRESS", ":9090"), value("HTTP_ADDRESS", ":8080")}
	if cfg.DatabaseURL == "" || cfg.GRPCAddress == "" || cfg.HTTPAddress == "" {
		return Config{}, fmt.Errorf("database URL, gRPC address, and HTTP address must be non-empty")
	}
	return cfg, nil
}
func value(name, fallback string) string {
	result, ok := os.LookupEnv(name)
	if !ok {
		return fallback
	}
	return strings.TrimSpace(result)
}
