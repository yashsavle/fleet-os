CREATE TABLE IF NOT EXISTS robots
(
    robot_id TEXT PRIMARY KEY,
    display_name TEXT NOT NULL,
    capabilities JSONB NOT NULL DEFAULT '[]'::JSONB,
    availability TEXT NOT NULL CHECK (availability IN ('ONLINE', 'OFFLINE')),
    operating_state TEXT NOT NULL,
    x_m DOUBLE PRECISION NOT NULL DEFAULT 0,
    y_m DOUBLE PRECISION NOT NULL DEFAULT 0,
    heading_rad DOUBLE PRECISION NOT NULL DEFAULT 0,
    battery_percent REAL NOT NULL CHECK (battery_percent BETWEEN 0 AND 100),
    registered_at TIMESTAMPTZ NOT NULL,
    last_heartbeat_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS robots_liveness_idx ON robots (last_heartbeat_at);

CREATE TABLE IF NOT EXISTS missions
(
    mission_id UUID PRIMARY KEY,
    required_capability TEXT NOT NULL,
    destination_x_m DOUBLE PRECISION NOT NULL,
    destination_y_m DOUBLE PRECISION NOT NULL,
    destination_heading_rad DOUBLE PRECISION NOT NULL,
    state TEXT NOT NULL CHECK (
        state IN ('QUEUED', 'ASSIGNED', 'RUNNING', 'COMPLETED', 'FAILED', 'CANCELLED')
    ),
    assigned_robot_id TEXT REFERENCES robots (robot_id),
    failure_reason TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS missions_queue_idx ON missions (state, created_at);
CREATE INDEX IF NOT EXISTS missions_robot_idx ON missions (assigned_robot_id, state);

CREATE TABLE IF NOT EXISTS mission_events
(
    event_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    mission_id UUID NOT NULL REFERENCES missions (mission_id) ON DELETE CASCADE,
    previous_state TEXT,
    next_state TEXT NOT NULL,
    robot_id TEXT REFERENCES robots (robot_id),
    reason TEXT NOT NULL DEFAULT '',
    occurred_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS mission_events_history_idx
    ON mission_events (mission_id, occurred_at, event_id);
