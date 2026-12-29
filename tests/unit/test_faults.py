from datetime import UTC, datetime, timedelta
from unittest.mock import MagicMock, patch

import pytest

from fleetos.v1.telemetry_pb2 import RobotTelemetry
from manager import Faults, main


def test_lifecycle_and_retry() -> None:
    faults = Faults()
    now = datetime.now(UTC)
    topic = "fleetos/v1/robots/robot-001/faults"
    report = RobotTelemetry(robot_id="robot-001")
    report.active_faults.add(code="TEST")
    report.observed_at.FromDatetime(now)
    faults.observe("wrong", report.SerializeToString(), now)
    assert not faults.active
    faults.observe(topic, report.SerializeToString(), now)
    later = now + timedelta(seconds=2)
    report.observed_at.FromDatetime(later)
    faults.observe(topic, report.SerializeToString(), later)
    assert faults.active["robot-001", "TEST"].startsAt == now
    report.ClearField("active_faults")
    faults.observe(topic, report.SerializeToString(), later)
    assert faults.active["robot-001", "TEST"].endsAt > later
    report.observed_at.FromDatetime(later + timedelta(seconds=1))
    faults.observe(topic, report.SerializeToString(), later)
    with patch("urllib.request.urlopen", side_effect=OSError), pytest.raises(OSError):
        faults.flush("http://alertmanager", later)
    assert faults.active
    with patch("urllib.request.urlopen"):
        faults.flush("http://alertmanager", later)
    assert not faults.active


def test_worker_reconnect_and_shutdown() -> None:
    with (
        patch("manager.mqtt.Client") as factory,
        patch("manager.signal.signal"),
        patch("manager.threading.Event") as event,
        patch("manager.urllib.request.urlopen", side_effect=OSError),
    ):
        client = factory.return_value
        event.return_value.is_set.side_effect = [False, False, True]

        def connect() -> None:
            client.on_connect(client, None, None, None, None)
            report = RobotTelemetry(robot_id="robot-001")
            report.observed_at.GetCurrentTime()
            report.active_faults.add(code="LOW")
            msg = MagicMock(topic="fleetos/v1/robots/robot-001/faults")
            msg.payload = report.SerializeToString()
            client.on_message(client, None, msg)
            client.on_message(client, None, MagicMock(payload=b"\xff"))

        client.loop_start.side_effect = connect
        main()
        client.subscribe.assert_called_once_with("fleetos/v1/robots/+/faults", qos=1)
        client.disconnect.assert_called_once()
        client.loop_stop.assert_called_once()
