# API gateway

`api-gateway` is the dashboard's only backend. It translates versioned REST and WebSocket APIs
into internal fleet-registry and mission-scheduler gRPC calls. It never connects to MQTT,
Postgres, or robot processes directly.

REST endpoints live under `/api/v1`; `/api/v1/ws` streams fleet and mission snapshots. The local
Compose endpoint is `http://127.0.0.1:18085`.
