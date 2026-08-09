package httpserver

import (
	"context"
	"errors"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

type fakePinger struct{ err error }

func (p fakePinger) Ping(context.Context) error { return p.err }

func TestHealthReadinessAndShutdown(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := listener.Addr().String()
	_ = listener.Close()
	ctx, cancel := context.WithCancel(context.Background())
	server := New(address, fakePinger{}, prometheus.NewRegistry())
	done := make(chan error, 1)
	go func() { done <- server.Run(ctx) }()
	var response *http.Response
	for range 20 {
		response, err = http.Get("http://" + address + "/readyz") //nolint:gosec,noctx
		if err == nil {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err != nil || response.StatusCode != http.StatusOK {
		t.Fatalf("ready response = %v, %v", response, err)
	}
	_ = response.Body.Close()
	cancel()
	if err := <-done; err != nil {
		t.Fatalf("Run() error = %v", err)
	}
}

func TestReadinessFailure(t *testing.T) {
	server := New(":0", fakePinger{err: errors.New("down")}, prometheus.NewRegistry())
	request, _ := http.NewRequest(http.MethodGet, "/readyz", nil)
	response := &responseRecorder{header: make(http.Header)}
	server.server.Handler.ServeHTTP(response, request)
	if response.status != http.StatusServiceUnavailable {
		t.Fatalf("status = %d", response.status)
	}
}

type responseRecorder struct {
	header http.Header
	status int
}

func (r *responseRecorder) Header() http.Header       { return r.header }
func (r *responseRecorder) Write([]byte) (int, error) { return 0, nil }
func (r *responseRecorder) WriteHeader(status int)    { r.status = status }
