"""Exercise real REST, MQTT, storage and Alertmanager boundaries."""
import json
import math
import time
import urllib.request
from datetime import UTC, datetime

import paho.mqtt.client as mqtt
from assert_clickhouse import EXPECTED_FLEET_SIZE, query

from fleetos.v1.telemetry_pb2 import RobotTelemetry

API = "http://api-gateway:8080/api/v1"
ALERTS = "http://alertmanager:9093/api/v2/alerts"


def request(url, body=None):
    data = json.dumps(body).encode() if body else None
    req = urllib.request.Request(url, data, {"Content-Type": "application/json"})
    with urllib.request.urlopen(req, timeout=3) as response:
        return json.load(response)


def mission():
    expected = {f"robot-{i+1:03d}" for i in range(EXPECTED_FLEET_SIZE)}
    start = time.time()
    job = request(API + "/missions", {
        "required_capability": "transport", "destination": {"x_m": 2, "y_m": 1},
    })
    robot = job["assigned_robot_id"]
    assert robot in expected, job
    previous = dict.fromkeys(expected, start)
    while time.time() - start < 35:
        fleet = {r["robot_id"]: r for r in request(API + "/robots")["robots"]}
        for key in expected:
            item = fleet[key]
            stamp = datetime.fromisoformat(item["last_heartbeat_at"]).timestamp()
            assert max(time.time() - stamp, stamp - previous[key]) <= 5, item
            previous[key] = stamp
            assert not item["operating_state"].endswith("FAULT")
        status = request(API + "/missions/" + job["mission_id"])
        if status["state"] == "MISSION_STATE_COMPLETED":
            break
        assert status["state"] in {"MISSION_STATE_ASSIGNED", "MISSION_STATE_RUNNING"}, status
        time.sleep(0.2)
    else:
        raise AssertionError(status)
    time.sleep(2)
    rows = query(f"""
        SELECT robot_id, count() AS samples, sum(length(fault_codes)) AS faults,
               argMax(x_m, observed_at) AS x, argMax(y_m, observed_at) AS y,
               argMax(linear_mps, observed_at) AS speed
        FROM fleetos.robot_telemetry
        WHERE observed_at >= fromUnixTimestamp64Milli({int(start*1000)})
        GROUP BY robot_id FORMAT JSON
    """)["data"]
    assert {r["robot_id"] for r in rows} == expected, rows
    assert all(int(r["samples"]) > 1 and not int(r["faults"]) for r in rows)
    final = next(r for r in rows if r["robot_id"] == robot)
    assert math.hypot(final["x"]-2, final["y"]-1) <= 0.06 and final["speed"] == 0, final
    print(f"verified mission completion and healthy telemetry for {len(expected)} robots")


def alerts():
    client = mqtt.Client(mqtt.CallbackAPIVersion.VERSION2)
    client.connect("emqx")
    client.loop_start()
    try:
        report = RobotTelemetry(robot_id="fault-probe")
        report.active_faults.add(code="TEST", message="Injected test")
        for firing in (True, False):
            if not firing:
                report.ClearField("active_faults")
            for _ in range(20):
                report.observed_at.FromDatetime(datetime.now(UTC))
                client.publish("fleetos/v1/robots/fault-probe/faults",
                               report.SerializeToString(), qos=1).wait_for_publish(2)
                time.sleep(0.5)
                matches = [a for a in request(ALERTS)
                           if a["labels"].get("robot_id") == "fault-probe"]
                if len(matches) == int(firing):
                    if firing:
                        assert matches[0]["labels"]["code"] == "TEST"
                        assert matches[0]["receivers"][0]["name"] == "fleet-operations"
                    break
            else:
                raise AssertionError((firing, matches))
    finally:
        client.disconnect()
        client.loop_stop()
    print("verified fault routing and resolution")


if __name__ == "__main__":
    mission()
    alerts()
