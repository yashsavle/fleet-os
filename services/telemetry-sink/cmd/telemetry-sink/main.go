// Command telemetry-sink persists Redpanda telemetry in ClickHouse.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/yashsavle/fleet-os/services/telemetry-sink/internal/config"
	"github.com/yashsavle/fleet-os/services/telemetry-sink/internal/consumer"
	"github.com/yashsavle/fleet-os/services/telemetry-sink/internal/health"
	"github.com/yashsavle/fleet-os/services/telemetry-sink/internal/httpserver"
	"github.com/yashsavle/fleet-os/services/telemetry-sink/internal/sink"
	"github.com/yashsavle/fleet-os/services/telemetry-sink/internal/store"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	cfg, err := config.Load()
	if err != nil {
		logger.Error("invalid configuration", "error", err)
		os.Exit(2)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	readiness := &health.Readiness{}

	clickhouse := store.NewClickHouse(
		cfg.ClickHouseURL,
		cfg.ClickHouseUser,
		cfg.ClickHousePass,
		cfg.ClickHouseDB,
		cfg.ClickHouseTable,
		cfg.ConnectTimeout,
	)
	connectCtx, cancel := context.WithTimeout(ctx, cfg.ConnectTimeout)
	if err := clickhouse.Ping(connectCtx); err != nil {
		cancel()
		logger.Error("connect to ClickHouse", "error", err)
		os.Exit(1)
	}
	cancel()
	readiness.SetClickHouse(true)

	registry := prometheus.NewRegistry()
	processor := sink.NewProcessor(clickhouse, sink.NewMetrics(registry), readiness, logger)
	kafkaConsumer, err := consumer.New(
		cfg.KafkaBrokers,
		cfg.KafkaTopic,
		cfg.KafkaGroup,
		cfg.BatchSize,
		cfg.FlushInterval,
		processor,
		readiness,
	)
	if err != nil {
		logger.Error("create Kafka consumer", "error", err)
		os.Exit(1)
	}
	defer kafkaConsumer.Close()

	connectCtx, cancel = context.WithTimeout(ctx, cfg.ConnectTimeout)
	if err := kafkaConsumer.Ping(connectCtx); err != nil {
		cancel()
		logger.Error("connect to Redpanda", "error", err)
		os.Exit(1)
	}
	cancel()

	server := httpserver.New(cfg.HTTPAddress, readiness, registry)
	serverErrors := make(chan error, 1)
	go func() { serverErrors <- server.Run(ctx) }()
	consumerErrors := make(chan error, 1)
	go func() { consumerErrors <- kafkaConsumer.Run(ctx) }()

	select {
	case err := <-serverErrors:
		if err != nil {
			logger.Error("HTTP server stopped", "error", err)
		}
	case err := <-consumerErrors:
		if err != nil {
			logger.Error("telemetry consumer stopped", "error", err)
		}
	case <-ctx.Done():
	}
	stop()
	logger.Info("telemetry sink stopped")
}
