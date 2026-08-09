from __future__ import annotations

import base64
import json
import os
import time
import urllib.error
import urllib.parse
import urllib.request
from typing import Any

PROMETHEUS_URL = os.environ.get("PROMETHEUS_URL", "http://prometheus:9090")
GRAFANA_URL = os.environ.get("GRAFANA_URL", "http://grafana:3000")
GRAFANA_USER = os.environ.get("GRAFANA_USER", "admin")
GRAFANA_PASSWORD = os.environ.get("GRAFANA_PASSWORD", "fleetos-local-only")


def get_json(url: str, *, authenticated: bool = False) -> dict[str, Any] | list[Any]:
    headers: dict[str, str] = {}
    if authenticated:
        credentials = base64.b64encode(
            f"{GRAFANA_USER}:{GRAFANA_PASSWORD}".encode()
        ).decode()
        headers["Authorization"] = f"Basic {credentials}"
    request = urllib.request.Request(url, headers=headers)
    with urllib.request.urlopen(request, timeout=3) as response:
        return json.load(response)


def validate() -> bool:
    targets = get_json(f"{PROMETHEUS_URL}/api/v1/targets")
    assert isinstance(targets, dict)
    active_targets = targets["data"]["activeTargets"]
    healthy_jobs = {
        target["labels"]["job"]
        for target in active_targets
        if target["health"] == "up"
    }
    expected_jobs = {
        "api-gateway",
        "fleet-registry",
        "mission-scheduler",
        "telemetry-ingester",
        "telemetry-sink",
    }
    if not expected_jobs.issubset(healthy_jobs):
        return False

    query = urllib.parse.urlencode(
        {"query": "fleetos_telemetry_ingester_messages_published_total"}
    )
    metrics = get_json(f"{PROMETHEUS_URL}/api/v1/query?{query}")
    assert isinstance(metrics, dict)
    if not metrics["data"]["result"]:
        return False

    registry_query = urllib.parse.urlencode(
        {"query": "fleetos_fleet_registry_requests_total"}
    )
    registry_metrics = get_json(f"{PROMETHEUS_URL}/api/v1/query?{registry_query}")
    assert isinstance(registry_metrics, dict)
    if not registry_metrics["data"]["result"]:
        return False

    gateway_query = urllib.parse.urlencode(
        {"query": "fleetos_api_gateway_requests_total"}
    )
    gateway_metrics = get_json(f"{PROMETHEUS_URL}/api/v1/query?{gateway_query}")
    assert isinstance(gateway_metrics, dict)
    if not gateway_metrics["data"]["result"]:
        return False

    health = get_json(f"{GRAFANA_URL}/api/health")
    assert isinstance(health, dict)
    if health.get("database") != "ok":
        return False

    dashboards = get_json(
        f"{GRAFANA_URL}/api/search?{urllib.parse.urlencode({'tag': 'fleet-os'})}",
        authenticated=True,
    )
    assert isinstance(dashboards, list)
    dashboard_uids = {dashboard["uid"] for dashboard in dashboards}
    if dashboard_uids != {"fleet-overview", "robot-detail"}:
        return False

    for datasource_uid in ("prometheus", "clickhouse"):
        datasource = get_json(
            f"{GRAFANA_URL}/api/datasources/uid/{datasource_uid}/health",
            authenticated=True,
        )
        assert isinstance(datasource, dict)
        if datasource.get("status") != "OK":
            return False
    return True


def main() -> None:
    deadline = time.monotonic() + 30
    last_error: Exception | None = None
    while time.monotonic() < deadline:
        try:
            if validate():
                print(
                    "validated five Prometheus targets, Fleet-OS metrics, Grafana data sources, "
                    "and two provisioned dashboards"
                )
                return
        except (
            AssertionError,
            KeyError,
            TypeError,
            urllib.error.HTTPError,
            urllib.error.URLError,
            TimeoutError,
        ) as error:
            last_error = error
        time.sleep(1)
    raise AssertionError(f"observability stack did not become ready: {last_error}")


if __name__ == "__main__":
    main()
