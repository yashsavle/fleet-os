# Mission scheduler

`mission-scheduler` queues missions in Postgres and atomically assigns the highest-battery online,
idle, capable robot, using distance and robot ID as deterministic tie breakers. It exposes the
internal `fleetos.v1.MissionSchedulerService` gRPC API and operational HTTP endpoints.
