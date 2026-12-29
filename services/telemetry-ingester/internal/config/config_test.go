package config

import (
	"testing"
	"time"
)

func TestLoadDefaults(t *testing.T) {
	t.Setenv("MQTT_URL", defaultMQTTURL)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.MQTTURL != defaultMQTTURL || cfg.MQTTTopic != defaultMQTTTopic {
		t.Fatalf("unexpected MQTT defaults: %+v", cfg)
	}
	if len(cfg.KafkaBrokers) != 1 || cfg.KafkaBrokers[0] != defaultKafkaBrokers {
		t.Fatalf("unexpected Kafka brokers: %v", cfg.KafkaBrokers)
	}
	if cfg.ConnectTimeout != defaultConnectWait {
		t.Fatalf("ConnectTimeout = %v, want %v", cfg.ConnectTimeout, defaultConnectWait)
	}
	if cfg.RegistryAddress != defaultRegistryAddr || cfg.DefaultCapability != defaultCapability {
		t.Fatalf("unexpected registry defaults: %+v", cfg)
	}
}

func TestLoadOverrides(t *testing.T) {
	t.Setenv("MQTT_URL", "tcp://broker:1883")
	t.Setenv("MQTT_CLIENT_ID", "ingester-test")
	t.Setenv("KAFKA_BROKERS", "one:9092, two:9092")
	t.Setenv("CONNECT_TIMEOUT", "2.5")
	t.Setenv("REGISTRY_ADDRESS", "registry:9090")
	t.Setenv("DEFAULT_ROBOT_CAPABILITY", "inspection")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.MQTTClientID != "ingester-test" {
		t.Fatalf("MQTTClientID = %q", cfg.MQTTClientID)
	}
	if len(cfg.KafkaBrokers) != 2 || cfg.KafkaBrokers[1] != "two:9092" {
		t.Fatalf("KafkaBrokers = %v", cfg.KafkaBrokers)
	}
	if cfg.ConnectTimeout != 2500*time.Millisecond {
		t.Fatalf("ConnectTimeout = %v", cfg.ConnectTimeout)
	}
	if cfg.RegistryAddress != "registry:9090" || cfg.DefaultCapability != "inspection" {
		t.Fatalf("unexpected registry overrides: %+v", cfg)
	}
}

func TestLoadRejectsInvalidValues(t *testing.T) {
	tests := []struct {
		name  string
		key   string
		value string
	}{
		{name: "empty MQTT URL", key: "MQTT_URL", value: " "},
		{name: "empty brokers", key: "KAFKA_BROKERS", value: " , "},
		{name: "bad timeout", key: "CONNECT_TIMEOUT", value: "nope"},
		{name: "negative timeout", key: "CONNECT_TIMEOUT", value: "-1"},
		{name: "empty registry", key: "REGISTRY_ADDRESS", value: " "},
		{name: "empty capability", key: "DEFAULT_ROBOT_CAPABILITY", value: " "},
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
