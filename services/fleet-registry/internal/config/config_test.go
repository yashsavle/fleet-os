package config

import "testing"

func TestLoadDefaults(t *testing.T) {
	for _, name := range []string{"DATABASE_URL", "GRPC_ADDRESS", "HTTP_ADDRESS"} {
		t.Setenv(name, "")
	}
	if _, err := Load(); err == nil {
		t.Fatal("Load() error = nil for explicitly empty configuration")
	}
}

func TestLoadEnvironment(t *testing.T) {
	t.Setenv("DATABASE_URL", " postgres://example ")
	t.Setenv("GRPC_ADDRESS", " :19090 ")
	t.Setenv("HTTP_ADDRESS", " :18080 ")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.DatabaseURL != "postgres://example" || cfg.GRPCAddress != ":19090" || cfg.HTTPAddress != ":18080" {
		t.Fatalf("Load() = %+v", cfg)
	}
}
