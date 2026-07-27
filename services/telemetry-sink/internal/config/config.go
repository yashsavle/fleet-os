// Package config loads and validates telemetry-sink configuration.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	defaultKafkaBrokers    = "redpanda:9092"
	defaultKafkaTopic      = "fleetos.telemetry.v1"
	defaultKafkaGroup      = "fleetos-telemetry-sink"
	defaultClickHouseURL   = "http://clickhouse:8123"
	defaultClickHouseDB    = "fleetos"
	defaultClickHouseTable = "robot_telemetry"
	defaultHTTPAddress     = ":8080"
	defaultBatchSize       = 250
	defaultFlushInterval   = time.Second
	defaultConnectTimeout  = 15 * time.Second
)

// Config contains all process configuration.
type Config struct {
	KafkaBrokers    []string
	KafkaTopic      string
	KafkaGroup      string
	ClickHouseURL   string
	ClickHouseUser  string
	ClickHousePass  string
	ClickHouseDB    string
	ClickHouseTable string
	HTTPAddress     string
	BatchSize       int
	FlushInterval   time.Duration
	ConnectTimeout  time.Duration
}

// Load reads configuration from environment variables and applies development defaults.
func Load() (Config, error) {
	batchSize, err := positiveIntEnv("BATCH_SIZE", defaultBatchSize)
	if err != nil {
		return Config{}, err
	}
	flushInterval, err := durationEnv("FLUSH_INTERVAL", defaultFlushInterval)
	if err != nil {
		return Config{}, err
	}
	connectTimeout, err := durationEnv("CONNECT_TIMEOUT", defaultConnectTimeout)
	if err != nil {
		return Config{}, err
	}

	cfg := Config{
		KafkaBrokers:    splitNonEmpty(stringEnv("KAFKA_BROKERS", defaultKafkaBrokers)),
		KafkaTopic:      stringEnv("KAFKA_TOPIC", defaultKafkaTopic),
		KafkaGroup:      stringEnv("KAFKA_GROUP", defaultKafkaGroup),
		ClickHouseURL:   strings.TrimRight(stringEnv("CLICKHOUSE_URL", defaultClickHouseURL), "/"),
		ClickHouseUser:  stringEnv("CLICKHOUSE_USER", "fleetos"),
		ClickHousePass:  stringEnv("CLICKHOUSE_PASSWORD", "fleetos-local-only"),
		ClickHouseDB:    stringEnv("CLICKHOUSE_DATABASE", defaultClickHouseDB),
		ClickHouseTable: stringEnv("CLICKHOUSE_TABLE", defaultClickHouseTable),
		HTTPAddress:     stringEnv("HTTP_ADDRESS", defaultHTTPAddress),
		BatchSize:       batchSize,
		FlushInterval:   flushInterval,
		ConnectTimeout:  connectTimeout,
	}

	if len(cfg.KafkaBrokers) == 0 || cfg.KafkaTopic == "" || cfg.KafkaGroup == "" {
		return Config{}, fmt.Errorf("Kafka brokers, topic, and group must be non-empty")
	}
	if cfg.ClickHouseURL == "" || cfg.ClickHouseUser == "" || cfg.ClickHouseDB == "" ||
		cfg.ClickHouseTable == "" {
		return Config{}, fmt.Errorf("ClickHouse URL, user, database, and table must be non-empty")
	}
	if cfg.HTTPAddress == "" {
		return Config{}, fmt.Errorf("HTTP address must be non-empty")
	}
	return cfg, nil
}

func stringEnv(name, fallback string) string {
	value, ok := os.LookupEnv(name)
	if !ok {
		return fallback
	}
	return strings.TrimSpace(value)
}

func splitNonEmpty(value string) []string {
	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

func positiveIntEnv(name string, fallback int) (int, error) {
	value, ok := os.LookupEnv(name)
	if !ok {
		return fallback, nil
	}
	parsed, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil || parsed <= 0 {
		return 0, fmt.Errorf("%s must be a positive integer", name)
	}
	return parsed, nil
}

func durationEnv(name string, fallback time.Duration) (time.Duration, error) {
	value, ok := os.LookupEnv(name)
	if !ok {
		return fallback, nil
	}
	seconds, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
	if err != nil || seconds <= 0 {
		return 0, fmt.Errorf("%s must be a positive number of seconds", name)
	}
	return time.Duration(seconds * float64(time.Second)), nil
}
