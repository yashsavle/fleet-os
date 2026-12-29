# 0006 — Lite mission control and fault snapshots

Use the existing velocity and stop commands for closed-loop control in one scheduler.
Postgres owns mission history. A command acknowledgement proves broker receipt only,
so the scheduler checks telemetry for arrival and idle state. The robot expires
commands locally if the scheduler disappears. This demo assumes synchronized clocks
and open space. Obstacle avoidance and multi-controller coordination remain future work.

Reuse RobotTelemetry on a separate MQTT fault topic for active faults, recovery and
periodic refresh. A Python process keeps the latest snapshot in memory and forwards
alerts to private Alertmanager. Refresh rebuilds active state after restart. Short
transient faults during downtime can be missed. ClickHouse retains telemetry history.
