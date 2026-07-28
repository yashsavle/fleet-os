# Phase 1 lite telemetry benchmark

## Result

The 2026-07-27 baseline ran locally on an Apple Silicon ARM64 host with Docker Desktop:

| Setting | Value |
|---|---:|
| Virtual robots | 50 |
| Publish rate | 10 Hz per robot |
| Duration | 30 seconds |
| MQTT QoS | 1 |
| Acknowledged publishes | 14,700 |
| Failed publishes | 0 |
| ClickHouse rows | 14,700 |
| Verified delivery ratio | 100% |
| Measured ClickHouse ingest rate | 494.22 rows/second |
| MQTT response time p95 | 13 ms |
| MQTT response time p99 | 21 ms |

This is a reproducible development baseline, not a claimed saturation limit. It exercises the
real Protobuf-over-MQTT boundary, telemetry ingester, Redpanda, telemetry sink, and ClickHouse.
The generator runs separately from the three-robot development agent.

## Reproduce

Docker Desktop is the only host prerequisite:

```bash
make load-lite
```

Results are written to `.artifacts/load/load-results.json` and Locust CSV files. The stack and
its test volumes are removed automatically after the run.

Override the profile without changing source:

```bash
LOAD_USERS=100 PUBLISH_HZ=10 LOAD_DURATION_SECONDS=60 make load-lite
```

The test fails if any publish fails, the expected robot identities do not reach ClickHouse, or
fewer than 95% of Locust-acknowledged publishes are persisted. The same test can be launched
manually from the **Telemetry load test** GitHub Actions workflow; its result files are retained
as workflow artifacts.
