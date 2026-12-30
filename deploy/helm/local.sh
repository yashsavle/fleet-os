#!/bin/sh
set -eu
chart=.artifacts/fleet-os
export KUBECONFIG="$PWD/.artifacts/kubeconfig"
mkdir -p "$chart/files"
cp -R deploy/helm/fleet-os/. "$chart/"
cp deploy/postgres/init/001_control_plane.sql "$chart/files/postgres.sql"
cp deploy/clickhouse/init/001_telemetry.sql "$chart/files/clickhouse.sql"
cp deploy/alertmanager.yml deploy/prometheus/prometheus.yml deploy/grafana/dashboards/*.json \
  deploy/grafana/provisioning/*/*.yml "$chart/files/"
helm lint "$chart" --strict
helm template fleetos "$chart" >/dev/null
case "${1:-lint}" in
  lint) exit ;;
  create)
    k3d cluster create fleetos --image rancher/k3s:v1.35.5-k3s1 --api-port 127.0.0.1:16550 \
      --no-lb --kubeconfig-update-default=false --kubeconfig-switch-context=false \
      --k3s-arg '--disable=traefik,servicelb,metrics-server@server:0'
    k3d kubeconfig merge fleetos --output "$KUBECONFIG" ;;
  import)
    k3d image import -c fleetos fleetos/api-gateway:local fleetos/fleet-registry:local fleetos/mission-scheduler:local fleetos/telemetry-ingester:local fleetos/telemetry-sink:local fleetos/dashboard:local fleetos/robot-agent:local fleetos/grafana:local
    exit ;;
  install)
    helm upgrade --install fleetos "$chart" --kube-context k3d-fleetos -n fleetos --create-namespace --wait --timeout 15m
    ;;
  smoke)
    COPYFILE_DISABLE=1 tar -C tests/integration -cf - assert_clickhouse.py mission.py |
      kubectl --context k3d-fleetos -n fleetos exec -i deploy/robot-agent -c robot-agent -- sh -ec '
        cd "$(mktemp -d)"
        tar -xf -
        export EXPECTED_FLEET_SIZE="$FLEET_SIZE"
        python mission.py
      '
    ;;
  *) exit 2 ;;
esac
