package httpserver

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/yashsavle/fleet-os/services/telemetry-sink/internal/health"
)

func TestHealthReadinessAndMetrics(t *testing.T) {
	readiness := &health.Readiness{}
	registry := prometheus.NewRegistry()
	server := New(":0", readiness, registry)
	handler := server.server.Handler

	tests := []struct {
		path       string
		wantStatus int
	}{
		{path: "/healthz", wantStatus: http.StatusOK},
		{path: "/readyz", wantStatus: http.StatusServiceUnavailable},
		{path: "/metrics", wantStatus: http.StatusOK},
	}
	for _, test := range tests {
		request := httptest.NewRequest(http.MethodGet, test.path, nil)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != test.wantStatus {
			t.Fatalf("%s status = %d, want %d", test.path, response.Code, test.wantStatus)
		}
	}

	readiness.SetKafka(true)
	readiness.SetClickHouse(true)
	request := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("ready status = %d", response.Code)
	}
}

func TestRunStopsOnCanceledContext(t *testing.T) {
	server := New("127.0.0.1:0", &health.Readiness{}, prometheus.NewRegistry())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := server.Run(ctx); err != nil {
		t.Fatalf("Run() error = %v", err)
	}
}
