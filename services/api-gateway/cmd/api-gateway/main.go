// Command api-gateway exposes the only dashboard-to-control-plane boundary.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/yashsavle/fleet-os/services/api-gateway/internal/api"
	"github.com/yashsavle/fleet-os/services/api-gateway/internal/config"
	"github.com/yashsavle/fleet-os/services/api-gateway/internal/httpserver"
	"github.com/yashsavle/fleet-os/services/api-gateway/internal/upstream"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	cfg, err := config.Load()
	if err != nil {
		logger.Error("invalid configuration", "error", err)
		os.Exit(2)
	}
	controlPlane, err := upstream.NewControlPlane(cfg.RegistryAddress, cfg.SchedulerAddress)
	if err != nil {
		logger.Error("create control-plane clients", "error", err)
		os.Exit(1)
	}
	defer controlPlane.Close()
	metrics := prometheus.NewRegistry()
	handler := api.New(controlPlane, cfg.AllowedOrigin, cfg.SnapshotInterval, metrics)
	server := httpserver.New(cfg.HTTPAddress, handler, controlPlane, metrics)
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	if err := server.Run(ctx); err != nil {
		logger.Error("API gateway stopped", "error", err)
		os.Exit(1)
	}
	logger.Info("API gateway stopped")
}
