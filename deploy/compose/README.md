# Local development stack

Run `make dev` to start EMQX, Redpanda, ClickHouse, the telemetry ingester, the telemetry sink,
and three lite robots. MQTT, Kafka, ClickHouse HTTP, service health, and the EMQX dashboard bind
only to localhost. Anonymous plaintext MQTT and the local database password are accepted solely
inside this development stack; cloud deployments require TLS, per-robot authentication, and
secret-managed database credentials.

Run `make integration-lite` for automated MQTT, Redpanda ingestion, ClickHouse history/latest
state, reconnect, readiness, and shutdown checks.

Local endpoints:

- EMQX dashboard: `http://127.0.0.1:18083`
- ClickHouse HTTP: `http://127.0.0.1:18123`
- Telemetry ingester health/metrics: `http://127.0.0.1:18080`
- Telemetry sink health/metrics: `http://127.0.0.1:18081`
