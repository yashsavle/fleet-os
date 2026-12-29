# Local development stack

Run `make dev` to start EMQX, Redpanda, ClickHouse, Postgres, the control plane, React dashboard,
telemetry services, and three lite robots. MQTT, Kafka, database ports, service health, and the EMQX dashboard bind
only to localhost. Anonymous plaintext MQTT and the local database password are accepted solely
inside this development stack; cloud deployments require TLS, per-robot authentication, and
secret-managed database credentials.

Run `make integration-lite` for automated registry gRPC persistence, MQTT/Redpanda ingestion,
ClickHouse history/latest state, reconnect, readiness, and shutdown checks.

Local endpoints:

- EMQX dashboard: `http://127.0.0.1:18083`
- ClickHouse HTTP: `http://127.0.0.1:18123`
- Telemetry ingester health/metrics: `http://127.0.0.1:18080`
- Telemetry sink health/metrics: `http://127.0.0.1:18081`
- Fleet registry health/metrics: `http://127.0.0.1:18082`
- Fleet registry gRPC: `127.0.0.1:19093`
- Mission scheduler health/metrics: `http://127.0.0.1:18084`
- Mission scheduler gRPC: `127.0.0.1:19094`
- API gateway REST/WebSocket: `http://127.0.0.1:18085/api/v1`
- React control center: `http://127.0.0.1:13001`
- Postgres: `127.0.0.1:15432`
