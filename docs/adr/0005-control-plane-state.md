# ADR-0005: Postgres-backed control-plane services

- Status: Accepted
- Date: 2026-08-09

## Context

Robot identity, liveness, mission queues, assignments, and lifecycle history must survive process
and pod replacement. The dashboard also needs a stable API boundary without direct database or
broker access.

## Decision

Postgres is the durable source of control-plane state. Fleet registry and mission scheduler remain
stateless Go services with versioned internal gRPC APIs. The API gateway is the only dashboard
backend and calls those services; it does not expose Postgres or MQTT. Mission transitions are
stored as append-only events alongside the current mission record so operator history is
reconstructable.

The local Compose stack uses one pinned Postgres 16 image and development-only credentials. Cloud
deployments keep Postgres private and inject credentials from managed secrets.

## Consequences

- Service replicas can be replaced without losing registry or mission state.
- Schema initialization and migration order become deployment concerns and are tested in Compose.
- The scheduler must use database transactions and row locking when assigning queued missions.
- Telemetry history remains in ClickHouse; control-plane services do not duplicate it into Postgres.
