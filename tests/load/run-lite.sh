#!/bin/sh
set -eu

compose_file="deploy/compose/dev.yml"
users="${LOAD_USERS:-50}"
spawn_rate="${LOAD_SPAWN_RATE:-25}"
publish_hz="${PUBLISH_HZ:-10}"
duration="${LOAD_DURATION_SECONDS:-30}"
results_dir=".artifacts/load"

cleanup() {
  docker compose -f "$compose_file" down --volumes --remove-orphans >/dev/null 2>&1 || true
}

dump_logs() {
  docker compose -f "$compose_file" logs --no-color >load-test.log
  cat load-test.log
}

trap cleanup EXIT INT TERM

mkdir -p "$results_dir"
find "$results_dir" -type f -delete

docker compose -f "$compose_file" build \
  telemetry-ingester telemetry-sink load-generator load-results-probe
if ! docker compose -f "$compose_file" up -d --wait \
  emqx redpanda clickhouse telemetry-ingester telemetry-sink; then
  dump_logs
  exit 1
fi

if ! docker compose -f "$compose_file" run --rm \
  -e LOAD_USERS="$users" \
  -e MQTT_HOST=emqx \
  -e MQTT_PORT=1883 \
  -e PUBLISH_HZ="$publish_hz" \
  load-generator \
  -f tests/load/locustfile.py \
  --headless \
  --users "$users" \
  --spawn-rate "$spawn_rate" \
  --run-time "${duration}s" \
  --stop-timeout 5 \
  --csv /results/load \
  --only-summary; then
  dump_logs
  exit 1
fi

if ! docker compose -f "$compose_file" run --rm \
  -e LOAD_USERS="$users" \
  load-results-probe; then
  dump_logs
  exit 1
fi

echo "load test passed; results written to $results_dir/load-results.json"
