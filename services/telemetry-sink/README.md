# Telemetry sink

The telemetry sink consumes `fleetos.telemetry.v1` from Redpanda, decodes the existing
`fleetos.v1.RobotTelemetry` Protobuf payload, and writes batches to ClickHouse. Kafka offsets
are committed only after ClickHouse accepts the batch. Malformed poison records are logged,
counted, and committed so they cannot halt the consumer group.

## Data model

`deploy/clickhouse/init/001_telemetry.sql` creates:

- `fleetos.robot_telemetry`: deduplicating telemetry history ordered by robot and observation.
- `fleetos.robot_latest`: a `ReplacingMergeTree` maintained by a materialized view.
- `fleetos.fleet_state`: the latest queryable row for each robot.

## Endpoints

- `GET /healthz`: process liveness.
- `GET /readyz`: ready only when both Redpanda and ClickHouse are reachable.
- `GET /metrics`: Prometheus counters and ClickHouse insertion latency.

## Configuration

| Variable | Default |
|---|---|
| `KAFKA_BROKERS` | `redpanda:9092` |
| `KAFKA_TOPIC` | `fleetos.telemetry.v1` |
| `KAFKA_GROUP` | `fleetos-telemetry-sink` |
| `CLICKHOUSE_URL` | `http://clickhouse:8123` |
| `CLICKHOUSE_DATABASE` | `fleetos` |
| `CLICKHOUSE_TABLE` | `robot_telemetry` |
| `BATCH_SIZE` | `250` |
| `FLUSH_INTERVAL` | `1` second |
| `HTTP_ADDRESS` | `:8080` |

The Compose password is for the private local development network only. Production
credentials must come from Kubernetes secrets and ClickHouse must remain private.
