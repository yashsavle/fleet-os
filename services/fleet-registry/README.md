# Fleet registry

`fleet-registry` is the durable source of robot identity, capability manifests, and liveness.
It exposes the internal `fleetos.v1.FleetRegistryService` gRPC API on port 9090 and operational
HTTP endpoints on port 8080. State is stored only in Postgres; callers never access the database
directly.

Configuration: `DATABASE_URL`, `GRPC_ADDRESS`, and `HTTP_ADDRESS`. The Compose defaults are for
private local development only.
