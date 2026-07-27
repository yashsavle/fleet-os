// Package sink validates Redpanda records and persists them to ClickHouse.
package sink

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"
	fleetosv1 "github.com/yashsavle/fleet-os/gen/go/fleetos/v1"
	"github.com/yashsavle/fleet-os/services/telemetry-sink/internal/health"
	"github.com/yashsavle/fleet-os/services/telemetry-sink/internal/store"
	"google.golang.org/protobuf/proto"
)

// Inserter persists a validated telemetry batch.
type Inserter interface {
	Insert(ctx context.Context, rows []store.TelemetryRow) error
}

// Processor converts Kafka records and writes one durable batch.
type Processor struct {
	inserter  Inserter
	metrics   *Metrics
	readiness *health.Readiness
	logger    *slog.Logger
}

// NewProcessor creates a telemetry batch processor.
func NewProcessor(
	inserter Inserter,
	metrics *Metrics,
	readiness *health.Readiness,
	logger *slog.Logger,
) *Processor {
	return &Processor{inserter: inserter, metrics: metrics, readiness: readiness, logger: logger}
}

// Process validates records and inserts all valid rows.
//
// Malformed records are deliberately rejected and returned as committable so a poison record
// cannot block the consumer group forever. Valid records remain uncommitted if insertion fails.
func (p *Processor) Process(
	ctx context.Context,
	records []*kgo.Record,
) ([]*kgo.Record, error) {
	rows := make([]store.TelemetryRow, 0, len(records))
	for _, record := range records {
		message := &fleetosv1.RobotTelemetry{}
		if err := proto.Unmarshal(record.Value, message); err != nil {
			p.reject(record, fmt.Errorf("decode Protobuf: %w", err))
			continue
		}
		row, err := store.RowFromTelemetry(message, sourceTopic(record))
		if err != nil {
			p.reject(record, err)
			continue
		}
		rows = append(rows, row)
	}

	if len(rows) == 0 {
		return records, nil
	}
	started := time.Now()
	if err := p.inserter.Insert(ctx, rows); err != nil {
		p.readiness.SetClickHouse(false)
		return nil, fmt.Errorf("insert ClickHouse batch: %w", err)
	}
	p.readiness.SetClickHouse(true)
	p.metrics.rows.Add(float64(len(rows)))
	p.metrics.batches.Inc()
	p.metrics.duration.Observe(time.Since(started).Seconds())
	return records, nil
}

func (p *Processor) reject(record *kgo.Record, err error) {
	p.metrics.rejected.Inc()
	p.logger.Warn(
		"telemetry record rejected",
		"topic", record.Topic,
		"partition", record.Partition,
		"offset", record.Offset,
		"error", err,
	)
}

func sourceTopic(record *kgo.Record) string {
	for _, header := range record.Headers {
		if header.Key == "mqtt_topic" {
			return string(header.Value)
		}
	}
	return ""
}
