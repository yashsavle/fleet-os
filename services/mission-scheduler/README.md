# Mission scheduler

`mission-scheduler` queues missions in Postgres and atomically assigns the highest-battery online,
idle, capable robot, using distance and robot ID as deterministic tie breakers. It exposes the
internal `fleetos.v1.MissionSchedulerService` gRPC API and operational HTTP endpoints.

The single lite controller reads registry pose every 200 ms and publishes non-retained
QoS 1 RobotCommand messages via MQTT_URL (default tcp://emqx:1883). Arrival requires an
idle observation within 6 cm and 0.06 radians. Faults and heartbeats older than five
seconds fail active missions. Cancellation stops command renewal. Queued jobs without
an eligible robot at dispatch still need manual resubmission.
