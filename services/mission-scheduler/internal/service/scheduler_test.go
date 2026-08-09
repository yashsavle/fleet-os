package service

import (
	"context"
	"errors"
	"github.com/prometheus/client_golang/prometheus"
	"testing"
	"time"

	fleetosv1 "github.com/yashsavle/fleet-os/gen/go/fleetos/v1"
	"github.com/yashsavle/fleet-os/services/mission-scheduler/internal/store"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type fakeMissions struct {
	mission *fleetosv1.Mission
	err     error
}

func (f *fakeMissions) Create(_ context.Context, id, capability string, destination *fleetosv1.Pose2D, _ time.Time) (*fleetosv1.Mission, error) {
	if f.err != nil {
		return nil, f.err
	}
	f.mission = &fleetosv1.Mission{MissionId: id, RequiredCapability: capability, Destination: destination, State: fleetosv1.MissionState_MISSION_STATE_QUEUED}
	return f.mission, nil
}
func (f *fakeMissions) Get(context.Context, string) (*fleetosv1.Mission, error) {
	if f.err != nil {
		return nil, f.err
	}
	if f.mission == nil {
		return nil, store.ErrNotFound
	}
	return f.mission, nil
}
func (f *fakeMissions) List(context.Context) ([]*fleetosv1.Mission, error) {
	if f.err != nil {
		return nil, f.err
	}
	if f.mission == nil {
		return nil, nil
	}
	return []*fleetosv1.Mission{f.mission}, nil
}
func (f *fakeMissions) Cancel(context.Context, string, time.Time) (*fleetosv1.Mission, error) {
	if f.err != nil {
		return nil, f.err
	}
	if f.mission == nil {
		return nil, store.ErrNotFound
	}
	f.mission.State = fleetosv1.MissionState_MISSION_STATE_CANCELLED
	return f.mission, nil
}

func TestMissionLifecycle(t *testing.T) {
	fake := &fakeMissions{}
	scheduler := New(fake, prometheus.NewRegistry())
	scheduler.newID = func() string { return "mission-001" }
	created, err := scheduler.CreateMission(context.Background(), &fleetosv1.CreateMissionRequest{RequiredCapability: " transport ", Destination: &fleetosv1.Pose2D{XM: 3}})
	if err != nil || created.GetMission().GetMissionId() != "mission-001" || created.GetMission().GetRequiredCapability() != "transport" {
		t.Fatalf("CreateMission() = %v, %v", created, err)
	}
	listed, err := scheduler.ListMissions(context.Background(), &fleetosv1.ListMissionsRequest{})
	if err != nil || len(listed.GetMissions()) != 1 {
		t.Fatalf("ListMissions() = %v, %v", listed, err)
	}
	cancelled, err := scheduler.CancelMission(context.Background(), &fleetosv1.CancelMissionRequest{MissionId: "mission-001"})
	if err != nil || cancelled.GetMission().GetState() != fleetosv1.MissionState_MISSION_STATE_CANCELLED {
		t.Fatalf("CancelMission() = %v, %v", cancelled, err)
	}
}

func TestValidationAndErrorMapping(t *testing.T) {
	scheduler := New(&fakeMissions{}, prometheus.NewRegistry())
	if _, err := scheduler.CreateMission(context.Background(), &fleetosv1.CreateMissionRequest{}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("create status = %v", status.Code(err))
	}
	if _, err := scheduler.GetMission(context.Background(), &fleetosv1.GetMissionRequest{}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("get status = %v", status.Code(err))
	}
	if _, err := scheduler.GetMission(context.Background(), &fleetosv1.GetMissionRequest{MissionId: "missing"}); status.Code(err) != codes.NotFound {
		t.Fatalf("get status = %v", status.Code(err))
	}
	if _, err := scheduler.CancelMission(context.Background(), &fleetosv1.CancelMissionRequest{MissionId: "missing"}); status.Code(err) != codes.NotFound {
		t.Fatalf("cancel status = %v", status.Code(err))
	}
	scheduler = New(&fakeMissions{err: store.ErrTerminal}, prometheus.NewRegistry())
	if _, err := scheduler.CancelMission(context.Background(), &fleetosv1.CancelMissionRequest{MissionId: "done"}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("cancel terminal status = %v", status.Code(err))
	}
	scheduler = New(&fakeMissions{err: errors.New("down")}, prometheus.NewRegistry())
	if _, err := scheduler.ListMissions(context.Background(), &fleetosv1.ListMissionsRequest{}); status.Code(err) != codes.Internal {
		t.Fatalf("list status = %v", status.Code(err))
	}
}
