// Package service implements fleet-registry gRPC behavior.
package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	fleetosv1 "github.com/yashsavle/fleet-os/gen/go/fleetos/v1"
	"github.com/yashsavle/fleet-os/services/fleet-registry/internal/store"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Registry handles validated fleet registry requests.
type Registry struct {
	fleetosv1.UnimplementedFleetRegistryServiceServer
	store    store.Registry
	now      func() time.Time
	requests *prometheus.CounterVec
}

// NewRegistry creates a fleet registry service.
func NewRegistry(registry store.Registry, registerer prometheus.Registerer) *Registry {
	requests := prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "fleetos_fleet_registry_requests_total",
		Help: "Total fleet-registry gRPC requests by method and result.",
	}, []string{"method", "result"})
	registerer.MustRegister(requests)
	return &Registry{store: registry, now: func() time.Time { return time.Now().UTC() }, requests: requests}
}

// RegisterRobot creates or refreshes a robot identity.
func (r *Registry) RegisterRobot(ctx context.Context, request *fleetosv1.RegisterRobotRequest) (*fleetosv1.RegisterRobotResponse, error) {
	if request == nil || strings.TrimSpace(request.GetRobotId()) == "" {
		r.record("register", "invalid")
		return nil, status.Error(codes.InvalidArgument, "robot_id is required")
	}
	displayName := strings.TrimSpace(request.GetDisplayName())
	if displayName == "" {
		displayName = request.GetRobotId()
	}
	for _, capability := range request.GetCapabilities() {
		if strings.TrimSpace(capability.GetName()) == "" {
			r.record("register", "invalid")
			return nil, status.Error(codes.InvalidArgument, "capability name is required")
		}
	}
	record, err := r.store.Register(ctx, request.GetRobotId(), displayName, request.GetCapabilities(), r.now())
	if err != nil {
		r.record("register", "error")
		return nil, status.Error(codes.Internal, "persist robot")
	}
	r.record("register", "ok")
	return &fleetosv1.RegisterRobotResponse{Robot: record}, nil
}

// HeartbeatRobot refreshes robot liveness and scheduling attributes.
func (r *Registry) HeartbeatRobot(ctx context.Context, request *fleetosv1.HeartbeatRobotRequest) (*fleetosv1.HeartbeatRobotResponse, error) {
	if request == nil || strings.TrimSpace(request.GetRobotId()) == "" || request.GetObservedAt() == nil || request.GetPose() == nil {
		r.record("heartbeat", "invalid")
		return nil, status.Error(codes.InvalidArgument, "robot_id, observed_at, and pose are required")
	}
	if err := request.GetObservedAt().CheckValid(); err != nil {
		r.record("heartbeat", "invalid")
		return nil, status.Error(codes.InvalidArgument, "observed_at is invalid")
	}
	if request.GetBatteryPercent() < 0 || request.GetBatteryPercent() > 100 {
		r.record("heartbeat", "invalid")
		return nil, status.Error(codes.InvalidArgument, "battery_percent must be between 0 and 100")
	}
	record, err := r.store.Heartbeat(
		ctx, request.GetRobotId(), request.GetObservedAt().AsTime(), request.GetOperatingState(),
		request.GetPose(), request.GetBatteryPercent(),
	)
	if errors.Is(err, store.ErrNotFound) {
		r.record("heartbeat", "not_found")
		return nil, status.Error(codes.NotFound, "robot is not registered")
	}
	if err != nil {
		r.record("heartbeat", "error")
		return nil, status.Error(codes.Internal, "persist heartbeat")
	}
	r.record("heartbeat", "ok")
	return &fleetosv1.HeartbeatRobotResponse{Robot: record}, nil
}

// GetRobot returns one registered robot.
func (r *Registry) GetRobot(ctx context.Context, request *fleetosv1.GetRobotRequest) (*fleetosv1.GetRobotResponse, error) {
	if request == nil || strings.TrimSpace(request.GetRobotId()) == "" {
		r.record("get", "invalid")
		return nil, status.Error(codes.InvalidArgument, "robot_id is required")
	}
	record, err := r.store.Get(ctx, request.GetRobotId(), r.now())
	if errors.Is(err, store.ErrNotFound) {
		r.record("get", "not_found")
		return nil, status.Error(codes.NotFound, "robot is not registered")
	}
	if err != nil {
		r.record("get", "error")
		return nil, status.Error(codes.Internal, "load robot")
	}
	r.record("get", "ok")
	return &fleetosv1.GetRobotResponse{Robot: record}, nil
}

// ListRobots returns the registered fleet.
func (r *Registry) ListRobots(ctx context.Context, _ *fleetosv1.ListRobotsRequest) (*fleetosv1.ListRobotsResponse, error) {
	records, err := r.store.List(ctx, r.now())
	if err != nil {
		r.record("list", "error")
		return nil, status.Error(codes.Internal, "list robots")
	}
	r.record("list", "ok")
	return &fleetosv1.ListRobotsResponse{Robots: records}, nil
}

func (r *Registry) record(method, result string) {
	r.requests.WithLabelValues(method, result).Inc()
}
