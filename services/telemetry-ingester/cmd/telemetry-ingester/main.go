// Command telemetry-ingester bridges MQTT telemetry into Redpanda.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/yashsavle/fleet-os/services/telemetry-ingester/internal/config"
	"github.com/yashsavle/fleet-os/services/telemetry-ingester/internal/health"
	"github.com/yashsavle/fleet-os/services/telemetry-ingester/internal/httpserver"
	"github.com/yashsavle/fleet-os/services/telemetry-ingester/internal/ingest"
	registrysync "github.com/yashsavle/fleet-os/services/telemetry-ingester/internal/registry"
	"github.com/yashsavle/fleet-os/services/telemetry-ingester/internal/source"
	"github.com/yashsavle/fleet-os/services/telemetry-ingester/internal/stream"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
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
	producer, err := stream.NewKafkaProducer(cfg.KafkaBrokers, cfg.KafkaTopic, readiness)
	if err != nil {
		logger.Error("create Kafka producer", "error", err)
		os.Exit(1)
	}
	defer producer.Close()

	connectCtx, cancel := context.WithTimeout(ctx, cfg.ConnectTimeout)
	if err := producer.Ping(connectCtx); err != nil {
		cancel()
		logger.Error("connect to Redpanda", "error", err)
		os.Exit(1)
	}
	cancel()

	registryConnection, err := grpc.NewClient(cfg.RegistryAddress, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		logger.Error("create fleet registry client", "error", err)
		os.Exit(1)
	}
	defer registryConnection.Close()
	fleetState := registrysync.NewSyncer(registryConnection, cfg.DefaultCapability, cfg.DefaultCapabilityVersion)

	metricsRegistry := prometheus.NewRegistry()
	handler := ingest.NewHandler(producer, fleetState, ingest.NewMetrics(metricsRegistry), logger)
	mqttSource := source.NewMQTTSource(
		cfg.MQTTURL,
		cfg.MQTTClientID,
		cfg.MQTTTopic,
		cfg.ConnectTimeout,
		handler,
		readiness,
		logger,
	)
	server := httpserver.New(cfg.HTTPAddress, readiness, metricsRegistry)

	serverErrors := make(chan error, 1)
	go func() { serverErrors <- server.Run(ctx) }()
	sourceErrors := make(chan error, 1)
	go func() { sourceErrors <- mqttSource.Run(ctx) }()

	select {
	case err := <-serverErrors:
		if err != nil {
			logger.Error("HTTP server stopped", "error", err)
		}
	case err := <-sourceErrors:
		if err != nil {
			logger.Error("MQTT source stopped", "error", err)
		}
	case <-ctx.Done():
	}
	stop()
	logger.Info("telemetry ingester stopped")
}
