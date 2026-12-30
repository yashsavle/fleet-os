# Fleet-OS delivery plan

This checklist tracks shipped, verified work. An item is checked only after its acceptance
criteria pass locally or in CI.

## Phase 0 — Foundation

- [x] Establish the Fleet-OS name and `fleetos.v1` technical namespace.
- [x] Scaffold repository tooling, contracts, lite backend, and robot agent.
- [x] Publish Protobuf telemetry from three lite robots to Compose-local EMQX at 5 Hz.
- [x] Pass contract lint, Python lint/type checks, unit tests, and the lite integration test.
- [x] Record ADRs 0001–0003.

## Phase 1 — Telemetry platform

- [x] Ingest MQTT telemetry into Redpanda.
- [x] Persist telemetry and fleet-state views in ClickHouse.
- [x] Add Prometheus metrics, Grafana dashboards, and a documented load test.

## Phase 2 — Control plane and dashboard

- [x] Build fleet registry, mission scheduler, API gateway, and Postgres schemas.
  - [x] Define registry and mission gRPC contracts and initialize the Postgres control-plane schema.
  - [x] Ship the Postgres-backed fleet registry with live gRPC and observability acceptance probes.
  - [x] Ship transactional capability/battery/distance-aware mission assignment and history.
  - [x] Ship the API gateway REST/WebSocket boundary with exact-origin browser policy.
- [x] Connect the React dashboard exclusively to the API gateway.
  - [x] Project live robot telemetry into the registry so the operator console shows the real lite fleet.
- [x] Add fault manager, Alertmanager, and the five-robot mission E2E test.

## Phase 3 — Cloud and delivery

- [ ] Provision an OCI k3s demo environment with Terraform.
- [x] Build eight application images locally for Linux AMD64 and ARM64.
- [x] Deploy the Helm stack to local k3d and verify missions, telemetry and alerts after restart.
- [ ] Verify publication of both architectures to GHCR after the first main build.
- [ ] Deploy protected release tags and host the dashboard on Cloudflare Pages.

## Phase 4 — OTA orchestration

- [ ] Implement canary rollouts, health gates, bake time, and automatic rollback.
- [ ] Add gateway endpoints, an OTA console, and a bad-image rollback test.

## Phase 5 — High-fidelity autonomy

- [ ] Add Gazebo Harmonic, Nav2, traffic coordination, and mixed-fleet support.
- [ ] Prove intersection deadlock detection and recovery.

## Phase 6 — Resilience and copilot

- [ ] Add pod/node chaos tests and publish the CI scorecard.
- [ ] Add evidence-based copilot tools, graded fault scenarios, and runbooks.
- [ ] Publish the flagship demo and architecture write-up.
