#!/bin/sh
# Limit peak memory on small Docker Desktop VMs. Each target builds both platforms.
set -eu
mkdir -p .artifacts
for target in dashboard api-gateway mission-scheduler fleet-registry telemetry-ingester telemetry-sink robot-agent grafana; do
  docker buildx bake "$target" --load --provenance=false --metadata-file ".artifacts/$target.json"
done
