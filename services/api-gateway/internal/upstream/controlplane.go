// Package upstream adapts internal gRPC services for the API gateway.
package upstream

import (
	"context"
	"fmt"

	fleetosv1 "github.com/yashsavle/fleet-os/gen/go/fleetos/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// ControlPlane owns gRPC connections to registry and scheduler.
type ControlPlane struct {
	registryConnection  *grpc.ClientConn
	schedulerConnection *grpc.ClientConn
	registry            fleetosv1.FleetRegistryServiceClient
	scheduler           fleetosv1.MissionSchedulerServiceClient
}

// NewControlPlane creates lazy, plaintext Compose-local gRPC clients.
func NewControlPlane(registryAddress, schedulerAddress string) (*ControlPlane, error) {
	registryConnection, err := grpc.NewClient(registryAddress, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("create registry client: %w", err)
	}
	schedulerConnection, err := grpc.NewClient(schedulerAddress, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		_ = registryConnection.Close()
		return nil, fmt.Errorf("create scheduler client: %w", err)
	}
	return &ControlPlane{
		registryConnection: registryConnection, schedulerConnection: schedulerConnection,
		registry:  fleetosv1.NewFleetRegistryServiceClient(registryConnection),
		scheduler: fleetosv1.NewMissionSchedulerServiceClient(schedulerConnection),
	}, nil
}

// Close releases both gRPC connections.
func (c *ControlPlane) Close() error {
	registryError := c.registryConnection.Close()
	schedulerError := c.schedulerConnection.Close()
	if registryError != nil {
		return registryError
	}
	return schedulerError
}

// ListRobots returns the registered fleet.
func (c *ControlPlane) ListRobots(ctx context.Context) ([]*fleetosv1.RobotRecord, error) {
	response, err := c.registry.ListRobots(ctx, &fleetosv1.ListRobotsRequest{})
	if err != nil {
		return nil, err
	}
	return response.GetRobots(), nil
}

// GetRobot returns one registered robot.
func (c *ControlPlane) GetRobot(ctx context.Context, robotID string) (*fleetosv1.RobotRecord, error) {
	response, err := c.registry.GetRobot(ctx, &fleetosv1.GetRobotRequest{RobotId: robotID})
	if err != nil {
		return nil, err
	}
	return response.GetRobot(), nil
}

// CreateMission queues and assigns a mission.
func (c *ControlPlane) CreateMission(ctx context.Context, request *fleetosv1.CreateMissionRequest) (*fleetosv1.Mission, error) {
	response, err := c.scheduler.CreateMission(ctx, request)
	if err != nil {
		return nil, err
	}
	return response.GetMission(), nil
}

// ListMissions returns durable mission history.
func (c *ControlPlane) ListMissions(ctx context.Context) ([]*fleetosv1.Mission, error) {
	response, err := c.scheduler.ListMissions(ctx, &fleetosv1.ListMissionsRequest{})
	if err != nil {
		return nil, err
	}
	return response.GetMissions(), nil
}

// GetMission returns one mission.
func (c *ControlPlane) GetMission(ctx context.Context, missionID string) (*fleetosv1.Mission, error) {
	response, err := c.scheduler.GetMission(ctx, &fleetosv1.GetMissionRequest{MissionId: missionID})
	if err != nil {
		return nil, err
	}
	return response.GetMission(), nil
}

// CancelMission cancels one non-terminal mission.
func (c *ControlPlane) CancelMission(ctx context.Context, missionID string) (*fleetosv1.Mission, error) {
	response, err := c.scheduler.CancelMission(ctx, &fleetosv1.CancelMissionRequest{MissionId: missionID})
	if err != nil {
		return nil, err
	}
	return response.GetMission(), nil
}

// Ready verifies both upstreams can serve list requests.
func (c *ControlPlane) Ready(ctx context.Context) error {
	if _, err := c.ListRobots(ctx); err != nil {
		return fmt.Errorf("registry unavailable: %w", err)
	}
	if _, err := c.ListMissions(ctx); err != nil {
		return fmt.Errorf("scheduler unavailable: %w", err)
	}
	return nil
}
