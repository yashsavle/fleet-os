package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	fleetosv1 "github.com/yashsavle/fleet-os/gen/go/fleetos/v1"
	"github.com/yashsavle/fleet-os/services/fleet-registry/internal/store"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type fakeRegistry struct {
	records map[string]*fleetosv1.RobotRecord
	err     error
}

func (f *fakeRegistry) Register(_ context.Context, id, name string, capabilities []*fleetosv1.RobotCapability, now time.Time) (*fleetosv1.RobotRecord, error) {
	if f.err != nil {
		return nil, f.err
	}
	record := &fleetosv1.RobotRecord{RobotId: id, DisplayName: name, Capabilities: capabilities, RegisteredAt: timestamppb.New(now)}
	f.records[id] = record
	return record, nil
}

func (f *fakeRegistry) Heartbeat(_ context.Context, id string, _ time.Time, state fleetosv1.RobotOperatingState, pose *fleetosv1.Pose2D, battery float32) (*fleetosv1.RobotRecord, error) {
	if f.err != nil {
		return nil, f.err
	}
	record, ok := f.records[id]
	if !ok {
		return nil, store.ErrNotFound
	}
	record.OperatingState, record.Pose, record.BatteryPercent = state, pose, battery
	return record, nil
}

func (f *fakeRegistry) Get(_ context.Context, id string, _ time.Time) (*fleetosv1.RobotRecord, error) {
	if f.err != nil {
		return nil, f.err
	}
	record, ok := f.records[id]
	if !ok {
		return nil, store.ErrNotFound
	}
	return record, nil
}

func (f *fakeRegistry) List(context.Context, time.Time) ([]*fleetosv1.RobotRecord, error) {
	if f.err != nil {
		return nil, f.err
	}
	records := make([]*fleetosv1.RobotRecord, 0, len(f.records))
	for _, record := range f.records {
		records = append(records, record)
	}
	return records, nil
}

func newTestService(fake *fakeRegistry) *Registry {
	return NewRegistry(fake, prometheus.NewRegistry())
}

func TestRegisterHeartbeatGetAndList(t *testing.T) {
	fake := &fakeRegistry{records: make(map[string]*fleetosv1.RobotRecord)}
	service := newTestService(fake)
	registered, err := service.RegisterRobot(context.Background(), &fleetosv1.RegisterRobotRequest{
		RobotId: "robot-001", Capabilities: []*fleetosv1.RobotCapability{{Name: "transport", Version: "1"}},
	})
	if err != nil || registered.GetRobot().GetDisplayName() != "robot-001" {
		t.Fatalf("RegisterRobot() = %v, %v", registered, err)
	}
	heartbeat, err := service.HeartbeatRobot(context.Background(), &fleetosv1.HeartbeatRobotRequest{
		RobotId: "robot-001", ObservedAt: timestamppb.Now(), Pose: &fleetosv1.Pose2D{XM: 2}, BatteryPercent: 75,
		OperatingState: fleetosv1.RobotOperatingState_ROBOT_OPERATING_STATE_MOVING,
	})
	if err != nil || heartbeat.GetRobot().GetBatteryPercent() != 75 {
		t.Fatalf("HeartbeatRobot() = %v, %v", heartbeat, err)
	}
	got, err := service.GetRobot(context.Background(), &fleetosv1.GetRobotRequest{RobotId: "robot-001"})
	if err != nil || got.GetRobot().GetPose().GetXM() != 2 {
		t.Fatalf("GetRobot() = %v, %v", got, err)
	}
	listed, err := service.ListRobots(context.Background(), &fleetosv1.ListRobotsRequest{})
	if err != nil || len(listed.GetRobots()) != 1 {
		t.Fatalf("ListRobots() = %v, %v", listed, err)
	}
}

func TestValidationAndNotFound(t *testing.T) {
	service := newTestService(&fakeRegistry{records: make(map[string]*fleetosv1.RobotRecord)})
	tests := []struct {
		name string
		call func() error
		code codes.Code
	}{
		{"register ID", func() error {
			_, err := service.RegisterRobot(context.Background(), &fleetosv1.RegisterRobotRequest{})
			return err
		}, codes.InvalidArgument},
		{"capability", func() error {
			_, err := service.RegisterRobot(context.Background(), &fleetosv1.RegisterRobotRequest{RobotId: "r", Capabilities: []*fleetosv1.RobotCapability{{}}})
			return err
		}, codes.InvalidArgument},
		{"heartbeat fields", func() error {
			_, err := service.HeartbeatRobot(context.Background(), &fleetosv1.HeartbeatRobotRequest{})
			return err
		}, codes.InvalidArgument},
		{"heartbeat battery", func() error {
			_, err := service.HeartbeatRobot(context.Background(), &fleetosv1.HeartbeatRobotRequest{RobotId: "r", ObservedAt: timestamppb.Now(), Pose: &fleetosv1.Pose2D{}, BatteryPercent: 101})
			return err
		}, codes.InvalidArgument},
		{"heartbeat missing", func() error {
			_, err := service.HeartbeatRobot(context.Background(), &fleetosv1.HeartbeatRobotRequest{RobotId: "r", ObservedAt: timestamppb.Now(), Pose: &fleetosv1.Pose2D{}})
			return err
		}, codes.NotFound},
		{"get ID", func() error {
			_, err := service.GetRobot(context.Background(), &fleetosv1.GetRobotRequest{})
			return err
		}, codes.InvalidArgument},
		{"get missing", func() error {
			_, err := service.GetRobot(context.Background(), &fleetosv1.GetRobotRequest{RobotId: "r"})
			return err
		}, codes.NotFound},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := status.Code(test.call()); got != test.code {
				t.Fatalf("status = %v, want %v", got, test.code)
			}
		})
	}
}

func TestStoreFailuresMapToInternal(t *testing.T) {
	service := newTestService(&fakeRegistry{records: make(map[string]*fleetosv1.RobotRecord), err: errors.New("database down")})
	if _, err := service.RegisterRobot(context.Background(), &fleetosv1.RegisterRobotRequest{RobotId: "r"}); status.Code(err) != codes.Internal {
		t.Fatalf("RegisterRobot() error = %v", err)
	}
	if _, err := service.ListRobots(context.Background(), &fleetosv1.ListRobotsRequest{}); status.Code(err) != codes.Internal {
		t.Fatalf("ListRobots() error = %v", err)
	}
}
