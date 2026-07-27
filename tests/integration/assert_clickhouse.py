from __future__ import annotations

import base64
import json
import os
import time
import urllib.error
import urllib.parse
import urllib.request
from typing import Any

EXPECTED_FLEET_SIZE = int(os.environ.get("EXPECTED_FLEET_SIZE", "3"))
CLICKHOUSE_URL = os.environ.get("CLICKHOUSE_URL", "http://clickhouse:8123")
CLICKHOUSE_USER = os.environ.get("CLICKHOUSE_USER", "fleetos")
CLICKHOUSE_PASSWORD = os.environ.get("CLICKHOUSE_PASSWORD", "fleetos-local-only")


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
    with urllib.request.urlopen(request, timeout=3) as response:
        return json.load(response)


def validate() -> bool:
    result = query(
        """
        SELECT
            robot_id,
            sequence,
            battery_percent,
            operating_state,
            source_topic
        FROM fleetos.fleet_state
        ORDER BY robot_id
        FORMAT JSON
        """
    )
    rows = result["data"]
    expected = [f"robot-{index:03d}" for index in range(1, EXPECTED_FLEET_SIZE + 1)]
    if [row["robot_id"] for row in rows] != expected:
        return False
    for row in rows:
        robot_id = row["robot_id"]
        if int(row["sequence"]) <= 0:
            raise AssertionError(f"{robot_id} has non-positive sequence: {row}")
        if not 0 <= float(row["battery_percent"]) <= 100:
            raise AssertionError(f"{robot_id} has invalid battery percentage: {row}")
        expected_topic = f"fleetos/v1/robots/{robot_id}/telemetry"
        if row["source_topic"] != expected_topic:
            raise AssertionError(f"{robot_id} has unexpected source topic: {row}")

    counts = query(
        """
        SELECT
            count() AS rows,
            uniqExact(robot_id) AS robots
        FROM fleetos.robot_telemetry FINAL
        FORMAT JSON
        """
    )["data"][0]
    if int(counts["rows"]) < EXPECTED_FLEET_SIZE:
        return False
    if int(counts["robots"]) != EXPECTED_FLEET_SIZE:
        raise AssertionError(f"unexpected telemetry identity counts: {counts}")
    return True


def main() -> None:
    deadline = time.monotonic() + 10
    last_error: Exception | None = None
    while time.monotonic() < deadline:
        try:
            if validate():
                print(
                    "validated ClickHouse history and latest fleet state "
                    f"for {EXPECTED_FLEET_SIZE} robots"
                )
                return
        except (urllib.error.URLError, TimeoutError, KeyError, IndexError) as error:
            last_error = error
        time.sleep(0.25)
    raise AssertionError(f"ClickHouse telemetry did not become ready: {last_error}")


if __name__ == "__main__":
    main()
