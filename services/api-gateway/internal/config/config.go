// Package config loads API gateway configuration.
package config

import (
	"fmt"
	"os"
	"strings"
	"time"
)

// Config contains API gateway process configuration.
type Config struct {
	HTTPAddress      string
	RegistryAddress  string
	SchedulerAddress string
	AllowedOrigin    string
	SnapshotInterval time.Duration
}

// Load reads configuration from environment variables and applies local defaults.
func Load() (Config, error) {
	cfg := Config{
		HTTPAddress:      value("HTTP_ADDRESS", ":8080"),
		RegistryAddress:  value("REGISTRY_ADDRESS", "fleet-registry:9090"),
		SchedulerAddress: value("SCHEDULER_ADDRESS", "mission-scheduler:9090"),
		AllowedOrigin:    value("ALLOWED_ORIGIN", "http://127.0.0.1:13001"),
		SnapshotInterval: 2 * time.Second,
	}
	if cfg.HTTPAddress == "" || cfg.RegistryAddress == "" || cfg.SchedulerAddress == "" || cfg.AllowedOrigin == "" {
		return Config{}, fmt.Errorf("HTTP, registry, scheduler, and allowed-origin values must be non-empty")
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
