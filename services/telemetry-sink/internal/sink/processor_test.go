package sink

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/twmb/franz-go/pkg/kgo"
	fleetosv1 "github.com/yashsavle/fleet-os/gen/go/fleetos/v1"
	"github.com/yashsavle/fleet-os/services/telemetry-sink/internal/health"
	"github.com/yashsavle/fleet-os/services/telemetry-sink/internal/store"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type fakeInserter struct {
	rows []store.TelemetryRow
	err  error
}

func (i *fakeInserter) Insert(_ context.Context, rows []store.TelemetryRow) error {
	i.rows = rows
	return i.err
}

func newTestProcessor(inserter Inserter, readiness *health.Readiness) *Processor {
	return NewProcessor(
		inserter,
		NewMetrics(prometheus.NewRegistry()),
		readiness,
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	)
}

func telemetryRecord(t *testing.T, robotID string) *kgo.Record {
	t.Helper()
	payload, err := proto.Marshal(&fleetosv1.RobotTelemetry{
		RobotId:    robotID,
		Sequence:   7,
		ObservedAt: timestamppb.New(time.Date(2026, time.July, 26, 12, 0, 0, 0, time.UTC)),
	})
	if err != nil {
		t.Fatalf("proto.Marshal() error = %v", err)
	}
	return &kgo.Record{
		Topic: "fleetos.telemetry.v1",
		Value: payload,
		Headers: []kgo.RecordHeader{
			{Key: "mqtt_topic", Value: []byte("fleetos/v1/robots/" + robotID + "/telemetry")},
		},
	}
}

func TestProcessPersistsValidBatch(t *testing.T) {
	inserter := &fakeInserter{}
	readiness := &health.Readiness{}
	readiness.SetKafka(true)
	records := []*kgo.Record{telemetryRecord(t, "robot-001"), telemetryRecord(t, "robot-002")}

	committable, err := newTestProcessor(inserter, readiness).Process(context.Background(), records)
	if err != nil {
		t.Fatalf("Process() error = %v", err)
	}
	if len(committable) != 2 || len(inserter.rows) != 2 ||
		inserter.rows[1].RobotID != "robot-002" {
		t.Fatalf("unexpected batch: committable=%d rows=%+v", len(committable), inserter.rows)
	}
	if inserter.rows[0].SourceTopic != "fleetos/v1/robots/robot-001/telemetry" {
		t.Fatalf("SourceTopic = %q", inserter.rows[0].SourceTopic)
	}
	if !readiness.Ready() {
		t.Fatal("successful insert should keep both dependencies ready")
	}
}

func TestProcessRejectsMalformedRecordsAndCommitsThem(t *testing.T) {
	inserter := &fakeInserter{}
	readiness := &health.Readiness{}
	readiness.SetKafka(true)
	readiness.SetClickHouse(true)
	records := []*kgo.Record{
		{Topic: "fleetos.telemetry.v1", Value: []byte{0xff}},
		telemetryRecord(t, ""),
	}

	committable, err := newTestProcessor(inserter, readiness).Process(context.Background(), records)
	if err != nil {
		t.Fatalf("Process() error = %v", err)
	}
	if len(committable) != 2 || len(inserter.rows) != 0 {
		t.Fatalf("unexpected poison record handling: committable=%d rows=%d", len(committable), len(inserter.rows))
	}
}

func TestProcessDoesNotCommitFailedInsert(t *testing.T) {
	wantErr := errors.New("database unavailable")
	readiness := &health.Readiness{}
	readiness.SetKafka(true)
	readiness.SetClickHouse(true)

	committable, err := newTestProcessor(
		&fakeInserter{err: wantErr},
		readiness,
	).Process(context.Background(), []*kgo.Record{telemetryRecord(t, "robot-001")})
	if !errors.Is(err, wantErr) {
		t.Fatalf("Process() error = %v, want wrapped %v", err, wantErr)
	}
	if committable != nil || readiness.Ready() {
		t.Fatalf("failed insert should not commit or remain ready: %v", committable)
	}
}

func TestSourceTopicMissingHeader(t *testing.T) {
	if got := sourceTopic(&kgo.Record{}); got != "" {
		t.Fatalf("sourceTopic() = %q", got)
	}
}
