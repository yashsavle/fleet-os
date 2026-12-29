# Fault manager

Run with `make dev`. The manager subscribes to `fleetos/v1/robots/+/faults` at QoS 1
on MQTT_HOST (default emqx). Each RobotTelemetry snapshot replaces that robot's active
faults. The manager deduplicates by robot and code, ignores older observations and
retries delivery to ALERTMANAGER_URL every second. Alerts expire after 30 seconds
without refresh. An empty snapshot resolves them explicitly.

The private fleet-operations receiver keeps alerts in local Alertmanager without
sending external notifications. Run `make integration-lite` to exercise firing and
resolution with an isolated fault-probe identity.
