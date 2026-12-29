package registry

import (
	"context"
	"testing"

	fleetosv1 "github.com/yashsavle/fleet-os/gen/go/fleetos/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type fakeRegistryClient struct {
	registrations []*fleetosv1.RegisterRobotRequest
	heartbeats    []*fleetosv1.HeartbeatRobotRequest
	notFoundOnce  bool
}

func (c *fakeRegistryClient) RegisterRobot(_ context.Context, request *fleetosv1.RegisterRobotRequest, _ ...grpc.CallOption) (*fleetosv1.RegisterRobotResponse, error) {
	c.registrations = append(c.registrations, request)
	return &fleetosv1.RegisterRobotResponse{}, nil
}

func (c *fakeRegistryClient) HeartbeatRobot(_ context.Context, request *fleetosv1.HeartbeatRobotRequest, _ ...grpc.CallOption) (*fleetosv1.HeartbeatRobotResponse, error) {
	c.heartbeats = append(c.heartbeats, request)
	if c.notFoundOnce {
		c.notFoundOnce = false
		return nil, status.Error(codes.NotFound, "missing")
	}
	return &fleetosv1.HeartbeatRobotResponse{}, nil
}

func (c *fakeRegistryClient) GetRobot(context.Context, *fleetosv1.GetRobotRequest, ...grpc.CallOption) (*fleetosv1.GetRobotResponse, error) {
	panic("not used")
}

func (c *fakeRegistryClient) ListRobots(context.Context, *fleetosv1.ListRobotsRequest, ...grpc.CallOption) (*fleetosv1.ListRobotsResponse, error) {
	panic("not used")
}

func TestUpdateRegistersOnceAndForwardsTelemetry(t *testing.T) {
	client := &fakeRegistryClient{}
	syncer := newSyncer(client, "transport", "1")
	telemetry := testTelemetry()

	if err := syncer.Update(context.Background(), telemetry); err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if err := syncer.Update(context.Background(), telemetry); err != nil {
		t.Fatalf("second Update() error = %v", err)
	}
	if len(client.registrations) != 1 || len(client.heartbeats) != 2 {
		t.Fatalf("registrations=%d heartbeats=%d", len(client.registrations), len(client.heartbeats))
	}
	if client.registrations[0].GetCapabilities()[0].GetName() != "transport" {
		t.Fatal("default capability was not registered")
	}
	if client.heartbeats[0].GetBatteryPercent() != 73 || client.heartbeats[0].GetPose().GetXM() != 2 {
		t.Fatal("heartbeat did not preserve telemetry state")
	}
}

func TestUpdateReregistersAfterRegistryStateLoss(t *testing.T) {
	client := &fakeRegistryClient{notFoundOnce: true}
	syncer := newSyncer(client, "transport", "1")

	if err := syncer.Update(context.Background(), testTelemetry()); err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if len(client.registrations) != 2 || len(client.heartbeats) != 2 {
		t.Fatalf("registrations=%d heartbeats=%d", len(client.registrations), len(client.heartbeats))
	}
}

func testTelemetry() *fleetosv1.RobotTelemetry {
	return &fleetosv1.RobotTelemetry{
		RobotId: "robot-001", ObservedAt: timestamppb.Now(),
		State: fleetosv1.RobotOperatingState_ROBOT_OPERATING_STATE_IDLE,
		Pose:  &fleetosv1.Pose2D{XM: 2, YM: 3}, BatteryPercent: 73,
	}
}
