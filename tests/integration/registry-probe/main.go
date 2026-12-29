// Command registry-probe verifies the live fleet-registry gRPC contract.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gorilla/websocket"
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
		Capabilities: []*fleetosv1.RobotCapability{{Name: "probe-only", Version: "1"}},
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
	schedulerConnection, err := grpc.NewClient("mission-scheduler:9090", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		fail("connect scheduler", err)
	}
	defer schedulerConnection.Close()
	scheduler := fleetosv1.NewMissionSchedulerServiceClient(schedulerConnection)
	created, err := scheduler.CreateMission(ctx, &fleetosv1.CreateMissionRequest{RequiredCapability: "probe-only", Destination: &fleetosv1.Pose2D{XM: 4, YM: 2}})
	if err != nil {
		fail("create mission", err)
	}
	if created.GetMission().GetState() != fleetosv1.MissionState_MISSION_STATE_ASSIGNED || created.GetMission().GetAssignedRobotId() != "probe-robot" {
		fail("mission assignment", fmt.Errorf("unexpected response: %v", created.GetMission()))
	}
	if _, err := scheduler.CancelMission(ctx, &fleetosv1.CancelMissionRequest{MissionId: created.GetMission().GetMissionId()}); err != nil {
		fail("cancel mission", err)
	}
	verifyGateway(ctx)
	fmt.Println("control-plane probe passed: registry, scheduling, REST, and WebSocket boundaries")
}

func verifyGateway(ctx context.Context) {
	client := &http.Client{Timeout: 5 * time.Second}
	robots := request(ctx, client, http.MethodGet, "http://api-gateway:8080/api/v1/robots", nil)
	if !bytes.Contains(robots, []byte("probe-robot")) {
		fail("gateway robots", fmt.Errorf("probe robot missing"))
	}
	payload := []byte(`{"required_capability":"probe-only","destination":{"x_m":6,"y_m":1}}`)
	mission := request(ctx, client, http.MethodPost, "http://api-gateway:8080/api/v1/missions", payload)
	if !bytes.Contains(mission, []byte("MISSION_STATE_ASSIGNED")) || !bytes.Contains(mission, []byte("probe-robot")) {
		fail("gateway mission", fmt.Errorf("mission was not assigned: %s", mission))
	}
	header := http.Header{"Origin": []string{"http://127.0.0.1:13001"}}
	connection, _, err := websocket.DefaultDialer.DialContext(ctx, "ws://api-gateway:8080/api/v1/ws", header)
	if err != nil {
		fail("gateway websocket", err)
	}
	defer connection.Close()
	_ = connection.SetReadDeadline(time.Now().Add(5 * time.Second))
	_, snapshot, err := connection.ReadMessage()
	if err != nil {
		fail("gateway websocket snapshot", err)
	}
	var document map[string]json.RawMessage
	if err := json.Unmarshal(snapshot, &document); err != nil || document["robots"] == nil || document["missions"] == nil {
		fail("gateway websocket JSON", fmt.Errorf("invalid snapshot: %s", snapshot))
	}
}

func request(ctx context.Context, client *http.Client, method, url string, body []byte) []byte {
	request, err := http.NewRequestWithContext(ctx, method, url, bytes.NewReader(body))
	if err != nil {
		fail("create HTTP request", err)
	}
	if len(body) > 0 {
		request.Header.Set("Content-Type", "application/json")
	}
	response, err := client.Do(request)
	if err != nil {
		fail("gateway HTTP request", err)
	}
	defer response.Body.Close()
	payload, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		fail("read gateway response", err)
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		fail("gateway HTTP status", fmt.Errorf("%s: %s", response.Status, strings.TrimSpace(string(payload))))
	}
	return payload
}

func fail(operation string, err error) {
	fmt.Fprintf(os.Stderr, "%s: %v\n", operation, err)
	os.Exit(1)
}
