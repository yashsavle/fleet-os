// Package registry projects validated telemetry into the fleet registry.
package registry

import (
	"context"
	"sync"

	fleetosv1 "github.com/yashsavle/fleet-os/gen/go/fleetos/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Syncer registers newly observed robots and refreshes their live state.
type Syncer struct {
	client       fleetosv1.FleetRegistryServiceClient
	capabilities []*fleetosv1.RobotCapability
	mu           sync.RWMutex
	registered   map[string]struct{}
}

// NewSyncer creates a telemetry-to-registry projection.
func NewSyncer(connection grpc.ClientConnInterface, capability, version string) *Syncer {
	return newSyncer(fleetosv1.NewFleetRegistryServiceClient(connection), capability, version)
}

func newSyncer(client fleetosv1.FleetRegistryServiceClient, capability, version string) *Syncer {
	return &Syncer{
		client:       client,
		capabilities: []*fleetosv1.RobotCapability{{Name: capability, Version: version}},
		registered:   make(map[string]struct{}),
	}
}

// Update ensures the robot exists, then forwards its current telemetry as a heartbeat.
func (s *Syncer) Update(ctx context.Context, telemetry *fleetosv1.RobotTelemetry) error {
	if !s.isRegistered(telemetry.GetRobotId()) {
		if err := s.register(ctx, telemetry.GetRobotId()); err != nil {
			return err
		}
	}

	err := s.heartbeat(ctx, telemetry)
	if status.Code(err) != codes.NotFound {
		return err
	}
	if err := s.register(ctx, telemetry.GetRobotId()); err != nil {
		return err
	}
	return s.heartbeat(ctx, telemetry)
}

func (s *Syncer) register(ctx context.Context, robotID string) error {
	_, err := s.client.RegisterRobot(ctx, &fleetosv1.RegisterRobotRequest{
		RobotId: robotID, DisplayName: robotID, Capabilities: s.capabilities,
	})
	if err == nil {
		s.mu.Lock()
		s.registered[robotID] = struct{}{}
		s.mu.Unlock()
	}
	return err
}

func (s *Syncer) heartbeat(ctx context.Context, telemetry *fleetosv1.RobotTelemetry) error {
	_, err := s.client.HeartbeatRobot(ctx, &fleetosv1.HeartbeatRobotRequest{
		RobotId: telemetry.GetRobotId(), ObservedAt: telemetry.GetObservedAt(),
		OperatingState: telemetry.GetState(), Pose: telemetry.GetPose(),
		BatteryPercent: telemetry.GetBatteryPercent(),
	})
	return err
}

func (s *Syncer) isRegistered(robotID string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, ok := s.registered[robotID]
	return ok
}
