package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/prometheus/client_golang/prometheus"
	fleetosv1 "github.com/yashsavle/fleet-os/gen/go/fleetos/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type fakeControlPlane struct {
	robots   []*fleetosv1.RobotRecord
	missions []*fleetosv1.Mission
	err      error
}

func (f *fakeControlPlane) ListRobots(context.Context) ([]*fleetosv1.RobotRecord, error) {
	return f.robots, f.err
}
func (f *fakeControlPlane) GetRobot(_ context.Context, id string) (*fleetosv1.RobotRecord, error) {
	if f.err != nil {
		return nil, f.err
	}
	for _, robot := range f.robots {
		if robot.GetRobotId() == id {
			return robot, nil
		}
	}
	return nil, status.Error(codes.NotFound, "missing")
}
func (f *fakeControlPlane) CreateMission(_ context.Context, request *fleetosv1.CreateMissionRequest) (*fleetosv1.Mission, error) {
	if f.err != nil {
		return nil, f.err
	}
	mission := &fleetosv1.Mission{MissionId: "mission-001", RequiredCapability: request.GetRequiredCapability(), Destination: request.GetDestination(), State: fleetosv1.MissionState_MISSION_STATE_QUEUED}
	f.missions = append(f.missions, mission)
	return mission, nil
}
func (f *fakeControlPlane) ListMissions(context.Context) ([]*fleetosv1.Mission, error) {
	return f.missions, f.err
}
func (f *fakeControlPlane) GetMission(_ context.Context, id string) (*fleetosv1.Mission, error) {
	if f.err != nil {
		return nil, f.err
	}
	for _, mission := range f.missions {
		if mission.GetMissionId() == id {
			return mission, nil
		}
	}
	return nil, status.Error(codes.NotFound, "missing")
}
func (f *fakeControlPlane) CancelMission(ctx context.Context, id string) (*fleetosv1.Mission, error) {
	mission, err := f.GetMission(ctx, id)
	if err != nil {
		return nil, err
	}
	mission.State = fleetosv1.MissionState_MISSION_STATE_CANCELLED
	return mission, nil
}

func TestRobotAndMissionREST(t *testing.T) {
	fake := &fakeControlPlane{robots: []*fleetosv1.RobotRecord{{RobotId: "robot-001"}}}
	handler := New(fake, "http://dashboard", time.Millisecond, prometheus.NewRegistry())
	tests := []struct {
		method, path, body string
		status             int
		contains           string
	}{
		{http.MethodGet, "/api/v1/robots", "", http.StatusOK, "robot-001"},
		{http.MethodGet, "/api/v1/robots/robot-001", "", http.StatusOK, "robot-001"},
		{http.MethodPost, "/api/v1/missions", `{"required_capability":"transport","destination":{"x_m":4}}`, http.StatusCreated, "mission-001"},
		{http.MethodGet, "/api/v1/missions", "", http.StatusOK, "mission-001"},
		{http.MethodPost, "/api/v1/missions/mission-001/cancel", "", http.StatusOK, "MISSION_STATE_CANCELLED"},
		{http.MethodGet, "/api/v1/robots/missing", "", http.StatusNotFound, "resource not found"},
		{http.MethodPost, "/api/v1/missions", `{}`, http.StatusBadRequest, "invalid mission request"},
	}
	for _, test := range tests {
		request := httptest.NewRequest(test.method, test.path, strings.NewReader(test.body))
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != test.status || !strings.Contains(response.Body.String(), test.contains) {
			t.Fatalf("%s %s = %d %s", test.method, test.path, response.Code, response.Body.String())
		}
	}
}

func TestUpstreamFailure(t *testing.T) {
	handler := New(&fakeControlPlane{err: status.Error(codes.Unavailable, "down")}, "http://dashboard", time.Second, prometheus.NewRegistry())
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/robots", nil))
	if response.Code != http.StatusBadGateway {
		t.Fatalf("status = %d", response.Code)
	}
}

func TestCORSPreflight(t *testing.T) {
	handler := New(&fakeControlPlane{}, "http://dashboard", time.Second, prometheus.NewRegistry())
	request := httptest.NewRequest(http.MethodOptions, "/api/v1/missions", nil)
	request.Header.Set("Origin", "http://dashboard")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusNoContent || response.Header().Get("Access-Control-Allow-Origin") != "http://dashboard" {
		t.Fatalf("preflight = %d, %v", response.Code, response.Header())
	}
	request = httptest.NewRequest(http.MethodOptions, "/api/v1/missions", nil)
	request.Header.Set("Origin", "https://evil.example")
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusForbidden {
		t.Fatalf("bad origin status = %d", response.Code)
	}
}

func TestWebSocketSnapshotAndOrigin(t *testing.T) {
	handler := New(&fakeControlPlane{robots: []*fleetosv1.RobotRecord{{RobotId: "robot-001"}}}, "http://dashboard", time.Hour, prometheus.NewRegistry())
	server := httptest.NewServer(handler)
	defer server.Close()
	url := "ws" + strings.TrimPrefix(server.URL, "http") + "/api/v1/ws"
	headers := http.Header{"Origin": []string{"http://dashboard"}}
	connection, _, err := websocket.DefaultDialer.Dial(url, headers)
	if err != nil {
		t.Fatalf("Dial() error = %v", err)
	}
	defer connection.Close()
	var snapshot map[string]any
	if err := connection.ReadJSON(&snapshot); err != nil {
		t.Fatalf("ReadJSON() error = %v", err)
	}
	if snapshot["robots"] == nil || snapshot["missions"] == nil {
		t.Fatalf("snapshot = %v", snapshot)
	}
	badHeaders := http.Header{"Origin": []string{"https://evil.example"}}
	if connection, response, err := websocket.DefaultDialer.Dial(url, badHeaders); err == nil || response.StatusCode != http.StatusForbidden {
		if connection != nil {
			_ = connection.Close()
		}
		t.Fatalf("bad origin response = %v, %v", response, err)
	}
}
