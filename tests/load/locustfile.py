"""Headless MQTT/Protobuf load generator for the Fleet-OS telemetry boundary."""

from __future__ import annotations

import itertools
import json
import os
import pathlib
import time

import gevent
import paho.mqtt.client as mqtt
from google.protobuf.timestamp_pb2 import Timestamp
from locust import User, constant_pacing, events, task
from locust.env import Environment

from fleetos.v1 import common_pb2, telemetry_pb2

MQTT_HOST = os.environ.get("MQTT_HOST", "emqx")
MQTT_PORT = int(os.environ.get("MQTT_PORT", "1883"))
PUBLISH_HZ = float(os.environ.get("PUBLISH_HZ", "10"))
ROBOT_COUNTER = itertools.count(1)
RESULTS_DIR = pathlib.Path(os.environ.get("RESULTS_DIR", "/results"))


@events.quitting.add_listener
def write_generator_summary(environment: Environment, **_kwargs: object) -> None:
    """Persist Locust's final counters after all users stop."""
    total = environment.stats.total
    summary = {
        "failed_publishes": total.num_failures,
        "published_messages": total.num_requests,
    }
    (RESULTS_DIR / "generator-summary.json").write_text(
        json.dumps(summary, indent=2, sort_keys=True) + "\n"
    )


class TelemetryRobot(User):
    """One Locust user models one robot publishing QoS 1 telemetry."""

    wait_time = constant_pacing(1.0 / PUBLISH_HZ)

    def on_start(self) -> None:
        index = next(ROBOT_COUNTER)
        self.robot_id = f"load-{index:04d}"
        self.sequence = 0
        self.client = mqtt.Client(
            callback_api_version=mqtt.CallbackAPIVersion.VERSION2,
            client_id=f"fleetos-load-{index:04d}",
            protocol=mqtt.MQTTv5,
        )
        self.client.connect(MQTT_HOST, MQTT_PORT, keepalive=30)
        self.client.loop_start()
        deadline = time.monotonic() + 5
        while not self.client.is_connected() and time.monotonic() < deadline:
            gevent.sleep(0.05)
        if not self.client.is_connected():
            raise RuntimeError(f"MQTT connection timed out for {self.robot_id}")

    def on_stop(self) -> None:
        self.client.disconnect()
        self.client.loop_stop()

    @task
    def publish_telemetry(self) -> None:
        started = time.perf_counter()
        self.sequence += 1
        observed_at = Timestamp()
        observed_at.GetCurrentTime()
        message = telemetry_pb2.RobotTelemetry(
            robot_id=self.robot_id,
            sequence=self.sequence,
            observed_at=observed_at,
            pose=common_pb2.Pose2D(
                x_m=self.sequence * 0.02,
                y_m=float(int(self.robot_id.removeprefix("load-"))) * 0.1,
                heading_rad=0.0,
            ),
            velocity=common_pb2.Twist2D(linear_mps=0.2, angular_rps=0.0),
            battery_percent=max(0.0, 100.0 - self.sequence * 0.001),
            state=common_pb2.ROBOT_OPERATING_STATE_MOVING,
        )
        payload = message.SerializeToString()
        topic = f"fleetos/v1/robots/{self.robot_id}/telemetry"

        error: Exception | None = None
        try:
            publish = self.client.publish(topic, payload, qos=1, retain=False)
            if publish.rc != mqtt.MQTT_ERR_SUCCESS:
                raise RuntimeError(f"MQTT publish returned {publish.rc}")
            publish.wait_for_publish(timeout=2.0)
            if not publish.is_published():
                raise TimeoutError("MQTT QoS 1 acknowledgement timed out")
        except Exception as exc:
            error = exc

        self.environment.events.request.fire(
            request_type="MQTT",
            name="telemetry_publish",
            response_time=(time.perf_counter() - started) * 1000,
            response_length=len(payload),
            exception=error,
        )
