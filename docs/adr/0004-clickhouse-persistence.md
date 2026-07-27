# ADR-0004: Persist telemetry with an explicit Redpanda consumer

- Status: Accepted
- Date: 2026-07-26

## Context

Redpanda provides durable transport but not fleet-history queries. ClickHouse must receive the
existing Protobuf telemetry without weakening the fleet boundary, losing retry semantics, or
allowing one malformed record to stop the consumer group. The platform also needs a cheap
latest-state query for dashboards and diagnostics.

## Decision

Run a stateless Go `telemetry-sink` consumer between Redpanda and ClickHouse. It decodes
`fleetos.v1.RobotTelemetry`, inserts bounded JSONEachRow batches through ClickHouse's private
HTTP interface, and commits Kafka offsets only after ClickHouse accepts the batch. Failed
inserts remain uncommitted and are retried after process restart. Malformed poison records are
logged, counted, and committed deliberately.

Store history in a `ReplacingMergeTree` keyed by robot, observation time, and sequence. Maintain
one row per robot in a second `ReplacingMergeTree` through a materialized view, and expose the
deduplicated result as `fleetos.fleet_state`.

## Consequences

The pipeline has explicit at-least-once behavior and can recover from ClickHouse interruption
without losing acknowledged Redpanda records. Latest-state queries stay simple while full
history remains available. The sink owns a small amount of schema-mapping code and must evolve
alongside future Protobuf additions.
