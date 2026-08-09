package config

import "testing"

func TestLoadEnvironment(t *testing.T) {
	t.Setenv("HTTP_ADDRESS", " :18000 ")
	t.Setenv("REGISTRY_ADDRESS", " registry:9000 ")
	t.Setenv("SCHEDULER_ADDRESS", " scheduler:9000 ")
	t.Setenv("ALLOWED_ORIGIN", " https://fleet.example ")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.HTTPAddress != ":18000" || cfg.RegistryAddress != "registry:9000" || cfg.SchedulerAddress != "scheduler:9000" || cfg.AllowedOrigin != "https://fleet.example" {
		t.Fatalf("Load() = %+v", cfg)
	}
}

func TestLoadRejectsEmpty(t *testing.T) {
	t.Setenv("HTTP_ADDRESS", "")
	if _, err := Load(); err == nil {
		t.Fatal("Load() error = nil")
	}
}
