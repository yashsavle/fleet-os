// Package health tracks telemetry-sink dependency readiness.
package health

import "sync/atomic"

// Readiness is true only while both Redpanda and ClickHouse are reachable.
type Readiness struct {
	kafka      atomic.Bool
	clickhouse atomic.Bool
}

// SetKafka updates Redpanda readiness.
func (r *Readiness) SetKafka(ready bool) {
	r.kafka.Store(ready)
}

// SetClickHouse updates ClickHouse readiness.
func (r *Readiness) SetClickHouse(ready bool) {
	r.clickhouse.Store(ready)
}

// Ready reports whether every required dependency is available.
func (r *Readiness) Ready() bool {
	return r.kafka.Load() && r.clickhouse.Load()
}
