#!/bin/sh
set -eu
export COMPOSE_PROJECT_NAME="fleetos-test-$$"
export FLEET_SIZE="${FLEET_SIZE:-5}"

compose_file="deploy/compose/dev.yml"

cleanup() {
  docker compose -f "$compose_file" down --volumes --remove-orphans >/dev/null 2>&1 || true
}

dump_logs() {
  docker compose -f "$compose_file" logs --no-color >integration.log
  cat integration.log
}

check_http() {
  label="$1"
  url="$2"
  attempt=1
  while ! curl --fail --silent --show-error "$url" >/dev/null; do
    if [ "$attempt" -ge 20 ]; then
      echo "$label did not become ready at $url" >&2
      return 1
    fi
    attempt=$((attempt + 1))
    sleep 0.5
  done
}

trap cleanup EXIT INT TERM

docker compose -f "$compose_file" build \
  fault-manager robot-agent telemetry-ingester telemetry-sink fleet-registry mission-scheduler api-gateway dashboard grafana telemetry-probe redpanda-probe \
  clickhouse-probe observability-probe registry-probe
if ! docker compose -f "$compose_file" up -d --wait \
  alertmanager fault-manager emqx redpanda clickhouse postgres fleet-registry mission-scheduler api-gateway dashboard telemetry-ingester telemetry-sink prometheus grafana robot-agent; then
  dump_logs
  exit 1
fi

if ! check_http "telemetry ingester health" http://127.0.0.1:18080/healthz \
  || ! check_http "telemetry ingester readiness" http://127.0.0.1:18080/readyz \
  || ! check_http "telemetry sink health" http://127.0.0.1:18081/healthz \
  || ! check_http "telemetry sink readiness" http://127.0.0.1:18081/readyz \
  || ! check_http "fleet registry health" http://127.0.0.1:18082/healthz \
  || ! check_http "fleet registry readiness" http://127.0.0.1:18082/readyz \
  || ! check_http "mission scheduler health" http://127.0.0.1:18084/healthz \
  || ! check_http "mission scheduler readiness" http://127.0.0.1:18084/readyz \
  || ! check_http "API gateway health" http://127.0.0.1:18085/healthz \
  || ! check_http "API gateway readiness" http://127.0.0.1:18085/readyz \
  || ! check_http "dashboard health" http://127.0.0.1:13001/healthz \
  || ! check_http "Prometheus readiness" http://127.0.0.1:19090/-/ready \
  || ! check_http "Grafana health" http://127.0.0.1:13000/api/health; then
  dump_logs
  exit 1
fi

if ! docker compose -f "$compose_file" run --rm registry-probe; then
  dump_logs
  exit 1
fi

if ! docker compose -f "$compose_file" run --rm telemetry-probe; then
  dump_logs
  exit 1
fi

if ! docker compose -f "$compose_file" run --rm redpanda-probe; then
  dump_logs
  exit 1
fi

if ! docker compose -f "$compose_file" run --rm clickhouse-probe; then
  dump_logs
  exit 1
fi

if ! docker compose -f "$compose_file" run --rm observability-probe; then
  dump_logs
  exit 1
fi

if ! docker compose -f "$compose_file" run --rm clickhouse-probe python tests/integration/mission.py; then
  dump_logs
  exit 1
fi
docker compose -f "$compose_file" exec -T postgres psql -U fleetos -Atc \
  "SELECT string_agg(next_state, ',' ORDER BY event_id) FROM mission_events
   WHERE mission_id IN (SELECT mission_id FROM missions WHERE required_capability='transport')" \
  | grep -Fx 'ASSIGNED,RUNNING,COMPLETED'

docker compose -f "$compose_file" restart emqx
docker compose -f "$compose_file" up -d --wait emqx

if ! docker compose -f "$compose_file" run --rm telemetry-probe; then
  dump_logs
  exit 1
fi

if ! docker compose -f "$compose_file" run --rm redpanda-probe; then
  dump_logs
  exit 1
fi

if ! docker compose -f "$compose_file" run --rm clickhouse-probe; then
  dump_logs
  exit 1
fi

if ! docker compose -f "$compose_file" run --rm observability-probe; then
  dump_logs
  exit 1
fi

agent_container="$(docker compose -f "$compose_file" ps -q robot-agent)"
ingester_container="$(docker compose -f "$compose_file" ps -q telemetry-ingester)"
sink_container="$(docker compose -f "$compose_file" ps -q telemetry-sink)"
docker compose -f "$compose_file" stop --timeout 10 robot-agent
docker compose -f "$compose_file" stop --timeout 10 telemetry-ingester
docker compose -f "$compose_file" stop --timeout 10 telemetry-sink
exit_code="$(docker inspect --format '{{.State.ExitCode}}' "$agent_container")"
if [ "$exit_code" -ne 0 ]; then
  dump_logs
  echo "robot agent exited with status $exit_code" >&2
  exit 1
fi

exit_code="$(docker inspect --format '{{.State.ExitCode}}' "$ingester_container")"
if [ "$exit_code" -ne 0 ]; then
  dump_logs
  echo "telemetry ingester exited with status $exit_code" >&2
  exit 1
fi

exit_code="$(docker inspect --format '{{.State.ExitCode}}' "$sink_container")"
if [ "$exit_code" -ne 0 ]; then
  dump_logs
  echo "telemetry sink exited with status $exit_code" >&2
  exit 1
fi

echo "lite integration passed: live fleet state, REST/WS, MQTT, Redpanda, ClickHouse, observability, reconnect, readiness, and graceful shutdown"
