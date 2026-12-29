"""Reconcile per-robot fault snapshots with Alertmanager."""
import os
import queue
import signal
import threading
import time
import urllib.request
from datetime import UTC, datetime, timedelta
from typing import Any

import paho.mqtt.client as mqtt
import structlog
from google.protobuf.message import DecodeError
from paho.mqtt.enums import CallbackAPIVersion
from pydantic import BaseModel

from fleetos.v1.telemetry_pb2 import RobotTelemetry

log = structlog.get_logger()


class Alert(BaseModel):
    labels: dict[str, str]
    annotations: dict[str, str]
    startsAt: datetime
    endsAt: datetime


class Faults:
    def __init__(self) -> None:
        self.active: dict[tuple[str, str], Alert] = {}
        self.seen: dict[str, int] = {}

    def observe(self, topic: str, data: bytes, now: datetime) -> None:
        report = RobotTelemetry.FromString(data)
        robot = report.robot_id
        stamp = report.observed_at.ToNanoseconds()
        if not robot or topic != f"fleetos/v1/robots/{robot}/faults":
            return
        if stamp <= self.seen.get(robot, 0):
            return
        self.seen[robot] = stamp
        current = {f.code: f.message for f in report.active_faults if f.code}
        for (rid, code), alert in self.active.items():
            if rid == robot and code not in current and alert.endsAt > now:
                alert.endsAt = now
                log.info("resolved", robot_id=robot, code=code)
        for code, message in current.items():
            previous = self.active.get((robot, code))
            start = previous.startsAt if previous and previous.endsAt > now else now
            if start == now:
                log.warning("firing", robot_id=robot, code=code)
            self.active[robot, code] = Alert(
                labels={"alertname": "RobotFault", "robot_id": robot, "code": code,
                        "severity": "critical"},
                annotations={"description": message}, startsAt=start,
                endsAt=now + timedelta(seconds=30),
            )

    def flush(self, url: str, now: datetime) -> None:
        if not self.active:
            return
        payload = "[" + ",".join(a.model_dump_json() for a in self.active.values()) + "]"
        req = urllib.request.Request(url, payload.encode(), {"Content-Type": "application/json"})
        with urllib.request.urlopen(req, timeout=2):
            self.active = {k: a for k, a in self.active.items() if a.endsAt > now}


def main() -> None:
    stop = threading.Event()
    signal.signal(signal.SIGTERM, lambda *_: stop.set())
    reports: queue.Queue[mqtt.MQTTMessage] = queue.Queue(maxsize=4096)
    client = mqtt.Client(CallbackAPIVersion.VERSION2)

    def subscribe(conn: mqtt.Client, _: Any, flags: Any, reason: Any, props: Any) -> None:
        conn.subscribe("fleetos/v1/robots/+/faults", qos=1)

    def receive(conn: mqtt.Client, _: Any, msg: mqtt.MQTTMessage) -> None:
        try:
            reports.put_nowait(msg)
        except queue.Full:
            log.error("fault_queue_full")

    client.on_connect = subscribe
    client.on_message = receive
    client.connect_async(os.getenv("MQTT_HOST", "emqx"))
    client.loop_start()
    faults = Faults()
    url = os.getenv("ALERTMANAGER_URL", "http://alertmanager:9093/api/v2/alerts")
    due = time.monotonic()
    while not stop.is_set():
        try:
            msg = reports.get(timeout=0.25)
            faults.observe(msg.topic, msg.payload, datetime.now(UTC))
        except queue.Empty:
            pass
        except DecodeError:
            log.warning("invalid_fault_report")
        if time.monotonic() >= due:
            try:
                faults.flush(url, datetime.now(UTC))
            except OSError as error:
                log.error("delivery_failed", error=str(error))
            due = time.monotonic() + 1
    client.disconnect()
    client.loop_stop()


if __name__ == "__main__":
    main()
