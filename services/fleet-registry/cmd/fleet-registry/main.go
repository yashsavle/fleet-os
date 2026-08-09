// Command fleet-registry owns durable robot identity and liveness.
package main

import (
	"context"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	fleetosv1 "github.com/yashsavle/fleet-os/gen/go/fleetos/v1"
	"github.com/yashsavle/fleet-os/services/fleet-registry/internal/config"
	"github.com/yashsavle/fleet-os/services/fleet-registry/internal/httpserver"
	"github.com/yashsavle/fleet-os/services/fleet-registry/internal/service"
	"github.com/yashsavle/fleet-os/services/fleet-registry/internal/store"
	"google.golang.org/grpc"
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
	connectContext, cancel := context.WithTimeout(ctx, 15*time.Second)
	database, err := store.NewPostgres(connectContext, cfg.DatabaseURL, cfg.HeartbeatTimeout)
	cancel()
	if err != nil {
		logger.Error("connect to Postgres", "error", err)
		os.Exit(1)
	}
	defer database.Close()
	listener, err := net.Listen("tcp", cfg.GRPCAddress)
	if err != nil {
		logger.Error("listen for gRPC", "error", err)
		os.Exit(1)
	}
	metrics := prometheus.NewRegistry()
	grpcServer := grpc.NewServer()
	fleetosv1.RegisterFleetRegistryServiceServer(grpcServer, service.NewRegistry(database, metrics))
	httpServer := httpserver.New(cfg.HTTPAddress, database, metrics)
	errorsChannel := make(chan error, 2)
	go func() { errorsChannel <- grpcServer.Serve(listener) }()
	go func() { errorsChannel <- httpServer.Run(ctx) }()
	select {
	case err := <-errorsChannel:
		if err != nil {
			logger.Error("server stopped", "error", err)
		}
	case <-ctx.Done():
	}
	stop()
	grpcServer.GracefulStop()
	logger.Info("fleet registry stopped")
}
