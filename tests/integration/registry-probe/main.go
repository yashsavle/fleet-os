// Command registry-probe verifies the live fleet-registry gRPC contract.
package main

import (
	"context"
	"fmt"
	"os"
	"time"

	fleetosv1 "github.com/yashsavle/fleet-os/gen/go/fleetos/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	connection, err := grpc.NewClient("fleet-registry:9090", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		fail("connect", err)
	}
	defer connection.Close()
	client := fleetosv1.NewFleetRegistryServiceClient(connection)
	registered, err := client.RegisterRobot(ctx, &fleetosv1.RegisterRobotRequest{
		RobotId: "probe-robot", DisplayName: "Integration Probe",
		Capabilities: []*fleetosv1.RobotCapability{{Name: "transport", Version: "1"}},
	})
	if err != nil {
		fail("register", err)
	}
	if registered.GetRobot().GetRobotId() != "probe-robot" {
		fail("register ID", fmt.Errorf("unexpected response"))
	}
	heartbeat, err := client.HeartbeatRobot(ctx, &fleetosv1.HeartbeatRobotRequest{
		RobotId: "probe-robot", ObservedAt: timestamppb.Now(),
		OperatingState: fleetosv1.RobotOperatingState_ROBOT_OPERATING_STATE_IDLE,
		Pose:           &fleetosv1.Pose2D{XM: 1.5, YM: 2.5}, BatteryPercent: 82,
	})
	if err != nil {
		fail("heartbeat", err)
	}
	if heartbeat.GetRobot().GetBatteryPercent() != 82 {
		fail("heartbeat battery", fmt.Errorf("unexpected response"))
	}
	robots, err := client.ListRobots(ctx, &fleetosv1.ListRobotsRequest{})
	if err != nil {
		fail("list", err)
	}
	found := false
	for _, robot := range robots.GetRobots() {
		if robot.GetRobotId() == "probe-robot" {
			found = true
		}
	}
	if !found {
		fail("list", fmt.Errorf("probe robot missing"))
	}
	fmt.Println("fleet registry probe passed: register, heartbeat, and list persisted through Postgres")
}

func fail(operation string, err error) {
	fmt.Fprintf(os.Stderr, "%s: %v\n", operation, err)
	os.Exit(1)
}
