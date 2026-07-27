package config

import (
	"testing"
	"time"
)

func TestLoadDefaults(t *testing.T) {
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if len(cfg.KafkaBrokers) != 1 || cfg.KafkaBrokers[0] != defaultKafkaBrokers {
		t.Fatalf("KafkaBrokers = %v", cfg.KafkaBrokers)
	}
	if cfg.BatchSize != defaultBatchSize || cfg.FlushInterval != defaultFlushInterval {
		t.Fatalf("unexpected batching defaults: %+v", cfg)
	}
}

func TestLoadOverrides(t *testing.T) {
	t.Setenv("KAFKA_BROKERS", "one:9092, two:9092")
	t.Setenv("BATCH_SIZE", "12")
	t.Setenv("FLUSH_INTERVAL", "0.25")
	t.Setenv("CONNECT_TIMEOUT", "2")
	t.Setenv("CLICKHOUSE_URL", "http://database:8123/")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if len(cfg.KafkaBrokers) != 2 || cfg.KafkaBrokers[1] != "two:9092" {
		t.Fatalf("KafkaBrokers = %v", cfg.KafkaBrokers)
	}
	if cfg.BatchSize != 12 || cfg.FlushInterval != 250*time.Millisecond {
		t.Fatalf("unexpected batching overrides: %+v", cfg)
	}
	if cfg.ConnectTimeout != 2*time.Second || cfg.ClickHouseURL != "http://database:8123" {
		t.Fatalf("unexpected connection overrides: %+v", cfg)
	}
}

func TestLoadRejectsInvalidValues(t *testing.T) {
	tests := []struct {
		name  string
		key   string
		value string
	}{
		{name: "empty brokers", key: "KAFKA_BROKERS", value: " , "},
		{name: "empty topic", key: "KAFKA_TOPIC", value: " "},
		{name: "empty ClickHouse URL", key: "CLICKHOUSE_URL", value: " "},
		{name: "bad batch size", key: "BATCH_SIZE", value: "zero"},
		{name: "negative batch size", key: "BATCH_SIZE", value: "-1"},
		{name: "bad flush interval", key: "FLUSH_INTERVAL", value: "later"},
		{name: "negative timeout", key: "CONNECT_TIMEOUT", value: "-1"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv(test.key, test.value)
			if _, err := Load(); err == nil {
				t.Fatal("Load() error = nil, want validation error")
			}
		})
	}
}
