// Command mission-scheduler queues and assigns durable missions.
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
	"github.com/yashsavle/fleet-os/services/mission-scheduler/internal/config"
	"github.com/yashsavle/fleet-os/services/mission-scheduler/internal/httpserver"
	"github.com/yashsavle/fleet-os/services/mission-scheduler/internal/service"
	"github.com/yashsavle/fleet-os/services/mission-scheduler/internal/store"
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
	connect, cancel := context.WithTimeout(ctx, 15*time.Second)
	database, err := store.NewPostgres(connect, cfg.DatabaseURL)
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
	fleetosv1.RegisterMissionSchedulerServiceServer(grpcServer, service.New(database, metrics))
	httpServer := httpserver.New(cfg.HTTPAddress, database, metrics)
	failures := make(chan error, 2)
	go func() { failures <- grpcServer.Serve(listener) }()
	go func() { failures <- httpServer.Run(ctx) }()
	select {
	case err := <-failures:
		if err != nil {
			logger.Error("server stopped", "error", err)
		}
	case <-ctx.Done():
	}
	stop()
	grpcServer.GracefulStop()
	logger.Info("mission scheduler stopped")
}
