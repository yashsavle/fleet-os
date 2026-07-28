from __future__ import annotations

import base64
import json
import os
import pathlib
import urllib.parse
import urllib.request
from typing import Any

CLICKHOUSE_URL = os.environ.get("CLICKHOUSE_URL", "http://clickhouse:8123")
CLICKHOUSE_USER = os.environ.get("CLICKHOUSE_USER", "fleetos")
CLICKHOUSE_PASSWORD = os.environ.get("CLICKHOUSE_PASSWORD", "fleetos-local-only")
EXPECTED_ROBOTS = int(os.environ.get("LOAD_USERS", "50"))
RESULTS_DIR = pathlib.Path(os.environ.get("RESULTS_DIR", "/results"))


def query(sql: str) -> dict[str, Any]:
    endpoint = f"{CLICKHOUSE_URL}/?{urllib.parse.urlencode({'query': sql})}"
    credentials = base64.b64encode(
        f"{CLICKHOUSE_USER}:{CLICKHOUSE_PASSWORD}".encode()
    ).decode()
    request = urllib.request.Request(
        endpoint,
        method="POST",
        headers={"Authorization": f"Basic {credentials}"},
    )
    with urllib.request.urlopen(request, timeout=5) as response:
        return json.load(response)


def published_count() -> tuple[int, int]:
    generator_summary = json.loads(
        (RESULTS_DIR / "generator-summary.json").read_text()
    )
    return (
        int(generator_summary["published_messages"]),
        int(generator_summary["failed_publishes"]),
    )


def main() -> None:
    acknowledged, failures = published_count()
    result = query(
        """
        SELECT
            count() AS rows,
            uniqExact(robot_id) AS robots,
            dateDiff('millisecond', min(observed_at), max(observed_at)) / 1000 AS span_seconds
        FROM fleetos.robot_telemetry FINAL
        WHERE startsWith(robot_id, 'load-')
        FORMAT JSON
        """
    )["data"][0]
    stored = int(result["rows"])
    robots = int(result["robots"])
    span_seconds = max(float(result["span_seconds"]), 0.001)
    verified_delivery_ratio = min(stored / acknowledged, 1.0) if acknowledged else 0.0
    measured_rows_per_second = stored / span_seconds

    summary = {
        "acknowledged_publishes": acknowledged,
        "failed_publishes": failures,
        "measured_rows_per_second": round(measured_rows_per_second, 2),
        "robots": robots,
        "stored_rows": stored,
        "telemetry_span_seconds": round(span_seconds, 3),
        "verified_delivery_ratio": round(verified_delivery_ratio, 4),
    }
    (RESULTS_DIR / "load-results.json").write_text(
        json.dumps(summary, indent=2, sort_keys=True) + "\n"
    )
    print(json.dumps(summary, indent=2, sort_keys=True))

    if failures:
        raise AssertionError(f"load generator recorded {failures} failed publishes")
    if robots != EXPECTED_ROBOTS:
        raise AssertionError(f"expected {EXPECTED_ROBOTS} robots, found {robots}")
    if verified_delivery_ratio < 0.95:
        raise AssertionError(
            f"verified delivery ratio below 95%: {verified_delivery_ratio:.2%}"
        )


if __name__ == "__main__":
    main()
