package store

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestClickHousePingAndInsert(t *testing.T) {
	var queries []string
	var inserted []TelemetryRow
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		username, password, ok := request.BasicAuth()
		if !ok || username != "fleetos" || password != "secret" {
			http.Error(writer, "unauthorized", http.StatusUnauthorized)
			return
		}
		query := request.URL.Query().Get("query")
		queries = append(queries, query)
		if strings.HasPrefix(query, "INSERT") {
			decoder := json.NewDecoder(request.Body)
			for decoder.More() {
				var row TelemetryRow
				if err := decoder.Decode(&row); err != nil {
					t.Errorf("Decode() error = %v", err)
					return
				}
				inserted = append(inserted, row)
			}
		}
		writer.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewClickHouse(server.URL, "fleetos", "secret", "fleetos", "robot_telemetry", time.Second)
	if err := client.Ping(context.Background()); err != nil {
		t.Fatalf("Ping() error = %v", err)
	}
	rows := []TelemetryRow{{RobotID: "robot-001"}, {RobotID: "robot-002"}}
	if err := client.Insert(context.Background(), rows); err != nil {
		t.Fatalf("Insert() error = %v", err)
	}
	if len(queries) != 2 || queries[0] != "SELECT 1" ||
		queries[1] != "INSERT INTO `fleetos`.`robot_telemetry` FORMAT JSONEachRow" {
		t.Fatalf("unexpected queries: %v", queries)
	}
	if len(inserted) != 2 || inserted[1].RobotID != "robot-002" {
		t.Fatalf("unexpected inserted rows: %+v", inserted)
	}
}

func TestClickHouseEmptyInsertDoesNotCallServer(t *testing.T) {
	called := false
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		called = true
	}))
	defer server.Close()
	client := NewClickHouse(server.URL, "", "", "fleetos", "robot_telemetry", time.Second)
	if err := client.Insert(context.Background(), nil); err != nil {
		t.Fatalf("Insert() error = %v", err)
	}
	if called {
		t.Fatal("empty insert called ClickHouse")
	}
}

func TestClickHouseReturnsServerAndTransportFailures(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		http.Error(writer, "table missing", http.StatusBadRequest)
	}))
	client := NewClickHouse(server.URL, "", "", "fleetos", "robot_telemetry", time.Second)
	if err := client.Ping(context.Background()); err == nil ||
		!strings.Contains(err.Error(), "table missing") {
		t.Fatalf("Ping() error = %v", err)
	}
	server.Close()
	if err := client.Ping(context.Background()); err == nil ||
		!strings.Contains(err.Error(), "execute ClickHouse request") {
		t.Fatalf("Ping() transport error = %v", err)
	}
}

func TestClickHouseRejectsInvalidURL(t *testing.T) {
	client := NewClickHouse("://bad", "", "", "fleetos", "robot_telemetry", time.Second)
	if err := client.Ping(context.Background()); err == nil {
		t.Fatal("Ping() error = nil")
	}
}

func TestQuoteIdentifierEscapesBackticks(t *testing.T) {
	if got := quoteIdentifier("fleet`os"); got != "`fleet``os`" {
		t.Fatalf("quoteIdentifier() = %q", got)
	}
}
