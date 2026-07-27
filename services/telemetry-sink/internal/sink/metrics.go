package sink

import "github.com/prometheus/client_golang/prometheus"

// Metrics contains telemetry persistence instrumentation.
type Metrics struct {
	rows     prometheus.Counter
	rejected prometheus.Counter
	batches  prometheus.Counter
	duration prometheus.Histogram
}

// NewMetrics registers telemetry-sink metrics.
func NewMetrics(registerer prometheus.Registerer) *Metrics {
	metrics := &Metrics{
		rows: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "fleetos_telemetry_sink_rows_total",
			Help: "Number of telemetry rows successfully persisted to ClickHouse.",
		}),
		rejected: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "fleetos_telemetry_sink_rejected_total",
			Help: "Number of malformed telemetry records rejected by the sink.",
		}),
		batches: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "fleetos_telemetry_sink_batches_total",
			Help: "Number of telemetry batches successfully persisted to ClickHouse.",
		}),
		duration: prometheus.NewHistogram(prometheus.HistogramOpts{
			Name:    "fleetos_telemetry_sink_insert_duration_seconds",
			Help:    "ClickHouse batch insertion duration in seconds.",
			Buckets: prometheus.DefBuckets,
		}),
	}
	registerer.MustRegister(metrics.rows, metrics.rejected, metrics.batches, metrics.duration)
	return metrics
}
