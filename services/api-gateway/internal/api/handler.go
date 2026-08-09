// Package api exposes the dashboard REST and WebSocket boundary.
package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/websocket"
	"github.com/prometheus/client_golang/prometheus"
	fleetosv1 "github.com/yashsavle/fleet-os/gen/go/fleetos/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ControlPlane is the gateway's internal service boundary.
type ControlPlane interface {
	ListRobots(context.Context) ([]*fleetosv1.RobotRecord, error)
	GetRobot(context.Context, string) (*fleetosv1.RobotRecord, error)
	CreateMission(context.Context, *fleetosv1.CreateMissionRequest) (*fleetosv1.Mission, error)
	ListMissions(context.Context) ([]*fleetosv1.Mission, error)
	GetMission(context.Context, string) (*fleetosv1.Mission, error)
	CancelMission(context.Context, string) (*fleetosv1.Mission, error)
}

// Handler serves versioned REST and WebSocket APIs.
type Handler struct {
	controlPlane     ControlPlane
	mux              *http.ServeMux
	marshal          protojson.MarshalOptions
	upgrader         websocket.Upgrader
	allowedOrigin    string
	snapshotInterval time.Duration
	requests         *prometheus.CounterVec
}

// New creates the API handler with an explicit browser origin policy.
func New(controlPlane ControlPlane, allowedOrigin string, snapshotInterval time.Duration, registerer prometheus.Registerer) *Handler {
	handler := &Handler{
		controlPlane: controlPlane, mux: http.NewServeMux(),
		marshal: protojson.MarshalOptions{UseProtoNames: true, EmitUnpopulated: true},
		upgrader: websocket.Upgrader{CheckOrigin: func(request *http.Request) bool {
			origin := request.Header.Get("Origin")
			return origin == "" || origin == allowedOrigin
		}},
		snapshotInterval: snapshotInterval,
		allowedOrigin:    allowedOrigin,
		requests:         prometheus.NewCounterVec(prometheus.CounterOpts{Name: "fleetos_api_gateway_requests_total", Help: "Total API gateway requests by route and result."}, []string{"route", "result"}),
	}
	registerer.MustRegister(handler.requests)
	handler.routes()
	return handler
}

// ServeHTTP dispatches API requests.
func (h *Handler) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	origin := request.Header.Get("Origin")
	if origin == h.allowedOrigin {
		writer.Header().Set("Access-Control-Allow-Origin", origin)
		writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		writer.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		writer.Header().Set("Vary", "Origin")
	}
	if request.Method == http.MethodOptions {
		if origin != h.allowedOrigin {
			h.problem(writer, "preflight", http.StatusForbidden, "origin is not allowed")
			return
		}
		writer.WriteHeader(http.StatusNoContent)
		return
	}
	h.mux.ServeHTTP(writer, request)
}

func (h *Handler) routes() {
	h.mux.HandleFunc("GET /api/v1/robots", h.listRobots)
	h.mux.HandleFunc("GET /api/v1/robots/{robot_id}", h.getRobot)
	h.mux.HandleFunc("POST /api/v1/missions", h.createMission)
	h.mux.HandleFunc("GET /api/v1/missions", h.listMissions)
	h.mux.HandleFunc("GET /api/v1/missions/{mission_id}", h.getMission)
	h.mux.HandleFunc("POST /api/v1/missions/{mission_id}/cancel", h.cancelMission)
	h.mux.HandleFunc("GET /api/v1/ws", h.streamSnapshots)
}

func (h *Handler) listRobots(writer http.ResponseWriter, request *http.Request) {
	robots, err := h.controlPlane.ListRobots(request.Context())
	if err != nil {
		h.upstreamError(writer, "robots", err)
		return
	}
	h.writeProto(writer, "robots", &fleetosv1.ListRobotsResponse{Robots: robots}, http.StatusOK)
}

func (h *Handler) getRobot(writer http.ResponseWriter, request *http.Request) {
	robot, err := h.controlPlane.GetRobot(request.Context(), request.PathValue("robot_id"))
	if err != nil {
		h.upstreamError(writer, "robot", err)
		return
	}
	h.writeProto(writer, "robot", robot, http.StatusOK)
}

type createMissionBody struct {
	RequiredCapability string `json:"required_capability"`
	Destination        struct {
		XM         float64 `json:"x_m"`
		YM         float64 `json:"y_m"`
		HeadingRad float64 `json:"heading_rad"`
	} `json:"destination"`
}

func (h *Handler) createMission(writer http.ResponseWriter, request *http.Request) {
	request.Body = http.MaxBytesReader(writer, request.Body, 1<<20)
	decoder := json.NewDecoder(request.Body)
	decoder.DisallowUnknownFields()
	var body createMissionBody
	if err := decoder.Decode(&body); err != nil || strings.TrimSpace(body.RequiredCapability) == "" {
		h.problem(writer, "missions", http.StatusBadRequest, "invalid mission request")
		return
	}
	mission, err := h.controlPlane.CreateMission(request.Context(), &fleetosv1.CreateMissionRequest{RequiredCapability: strings.TrimSpace(body.RequiredCapability), Destination: &fleetosv1.Pose2D{XM: body.Destination.XM, YM: body.Destination.YM, HeadingRad: body.Destination.HeadingRad}})
	if err != nil {
		h.upstreamError(writer, "missions", err)
		return
	}
	h.writeProto(writer, "missions", mission, http.StatusCreated)
}

func (h *Handler) listMissions(writer http.ResponseWriter, request *http.Request) {
	missions, err := h.controlPlane.ListMissions(request.Context())
	if err != nil {
		h.upstreamError(writer, "missions", err)
		return
	}
	h.writeProto(writer, "missions", &fleetosv1.ListMissionsResponse{Missions: missions}, http.StatusOK)
}

func (h *Handler) getMission(writer http.ResponseWriter, request *http.Request) {
	mission, err := h.controlPlane.GetMission(request.Context(), request.PathValue("mission_id"))
	if err != nil {
		h.upstreamError(writer, "mission", err)
		return
	}
	h.writeProto(writer, "mission", mission, http.StatusOK)
}

func (h *Handler) cancelMission(writer http.ResponseWriter, request *http.Request) {
	mission, err := h.controlPlane.CancelMission(request.Context(), request.PathValue("mission_id"))
	if err != nil {
		h.upstreamError(writer, "mission_cancel", err)
		return
	}
	h.writeProto(writer, "mission_cancel", mission, http.StatusOK)
}

func (h *Handler) streamSnapshots(writer http.ResponseWriter, request *http.Request) {
	connection, err := h.upgrader.Upgrade(writer, request, nil)
	if err != nil {
		return
	}
	defer connection.Close()
	ticker := time.NewTicker(h.snapshotInterval)
	defer ticker.Stop()
	for {
		if err := h.writeSnapshot(request.Context(), connection); err != nil {
			return
		}
		select {
		case <-request.Context().Done():
			return
		case <-ticker.C:
		}
	}
}

func (h *Handler) writeSnapshot(ctx context.Context, connection *websocket.Conn) error {
	robots, err := h.controlPlane.ListRobots(ctx)
	if err != nil {
		return err
	}
	missions, err := h.controlPlane.ListMissions(ctx)
	if err != nil {
		return err
	}
	robotsJSON, err := h.marshal.Marshal(&fleetosv1.ListRobotsResponse{Robots: robots})
	if err != nil {
		return err
	}
	missionsJSON, err := h.marshal.Marshal(&fleetosv1.ListMissionsResponse{Missions: missions})
	if err != nil {
		return err
	}
	return connection.WriteJSON(map[string]json.RawMessage{"robots": robotsJSON, "missions": missionsJSON})
}

func (h *Handler) writeProto(writer http.ResponseWriter, route string, message proto.Message, code int) {
	payload, err := h.marshal.Marshal(message)
	if err != nil {
		h.problem(writer, route, http.StatusInternalServerError, "encode response")
		return
	}
	h.requests.WithLabelValues(route, "ok").Inc()
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(code)
	_, _ = writer.Write(payload)
}

func (h *Handler) upstreamError(writer http.ResponseWriter, route string, err error) {
	code := http.StatusBadGateway
	detail := "control plane unavailable"
	if status.Code(err) == codes.NotFound {
		code, detail = http.StatusNotFound, "resource not found"
	}
	if status.Code(err) == codes.FailedPrecondition {
		code, detail = http.StatusConflict, "mission cannot transition"
	}
	h.problem(writer, route, code, detail)
}

func (h *Handler) problem(writer http.ResponseWriter, route string, code int, detail string) {
	h.requests.WithLabelValues(route, "error").Inc()
	writer.Header().Set("Content-Type", "application/problem+json")
	writer.WriteHeader(code)
	_ = json.NewEncoder(writer).Encode(map[string]any{"status": code, "detail": detail})
}
