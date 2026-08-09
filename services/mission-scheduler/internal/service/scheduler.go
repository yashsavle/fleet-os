// Package service implements mission-scheduler gRPC behavior.
package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus"
	fleetosv1 "github.com/yashsavle/fleet-os/gen/go/fleetos/v1"
	"github.com/yashsavle/fleet-os/services/mission-scheduler/internal/store"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Scheduler validates requests and delegates durable scheduling decisions.
type Scheduler struct {
	fleetosv1.UnimplementedMissionSchedulerServiceServer
	store    store.Missions
	now      func() time.Time
	newID    func() string
	requests prometheus.Counter
}

// New creates a mission scheduler service.
func New(missions store.Missions, registerer prometheus.Registerer) *Scheduler {
	requests := prometheus.NewCounter(prometheus.CounterOpts{Name: "fleetos_mission_scheduler_requests_total", Help: "Total mission-scheduler gRPC requests."})
	registerer.MustRegister(requests)
	return &Scheduler{store: missions, now: func() time.Time { return time.Now().UTC() }, newID: func() string { return uuid.NewString() }, requests: requests}
}

// CreateMission validates and schedules one mission.
func (s *Scheduler) CreateMission(ctx context.Context, request *fleetosv1.CreateMissionRequest) (*fleetosv1.CreateMissionResponse, error) {
	s.requests.Inc()
	if request == nil || strings.TrimSpace(request.GetRequiredCapability()) == "" || request.GetDestination() == nil {
		return nil, status.Error(codes.InvalidArgument, "required_capability and destination are required")
	}
	mission, err := s.store.Create(ctx, s.newID(), strings.TrimSpace(request.GetRequiredCapability()), request.GetDestination(), s.now())
	if err != nil {
		return nil, status.Error(codes.Internal, "schedule mission")
	}
	return &fleetosv1.CreateMissionResponse{Mission: mission}, nil
}

// GetMission returns one mission.
func (s *Scheduler) GetMission(ctx context.Context, request *fleetosv1.GetMissionRequest) (*fleetosv1.GetMissionResponse, error) {
	s.requests.Inc()
	if request == nil || strings.TrimSpace(request.GetMissionId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "mission_id is required")
	}
	mission, err := s.store.Get(ctx, request.GetMissionId())
	if errors.Is(err, store.ErrNotFound) {
		return nil, status.Error(codes.NotFound, "mission not found")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, "load mission")
	}
	return &fleetosv1.GetMissionResponse{Mission: mission}, nil
}

// ListMissions returns durable mission history.
func (s *Scheduler) ListMissions(ctx context.Context, _ *fleetosv1.ListMissionsRequest) (*fleetosv1.ListMissionsResponse, error) {
	s.requests.Inc()
	missions, err := s.store.List(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, "list missions")
	}
	return &fleetosv1.ListMissionsResponse{Missions: missions}, nil
}

// CancelMission cancels one non-terminal mission.
func (s *Scheduler) CancelMission(ctx context.Context, request *fleetosv1.CancelMissionRequest) (*fleetosv1.CancelMissionResponse, error) {
	s.requests.Inc()
	if request == nil || strings.TrimSpace(request.GetMissionId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "mission_id is required")
	}
	mission, err := s.store.Cancel(ctx, request.GetMissionId(), s.now())
	if errors.Is(err, store.ErrNotFound) {
		return nil, status.Error(codes.NotFound, "mission not found")
	}
	if errors.Is(err, store.ErrTerminal) {
		return nil, status.Error(codes.FailedPrecondition, "mission is already terminal")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, "cancel mission")
	}
	return &fleetosv1.CancelMissionResponse{Mission: mission}, nil
}
