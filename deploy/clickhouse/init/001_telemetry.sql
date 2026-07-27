CREATE DATABASE IF NOT EXISTS fleetos;

CREATE TABLE IF NOT EXISTS fleetos.robot_telemetry
(
    robot_id String,
    sequence UInt64,
    observed_at DateTime64(9, 'UTC'),
    x_m Float64,
    y_m Float64,
    heading_rad Float64,
    linear_mps Float64,
    angular_rps Float64,
    battery_percent Float32,
    operating_state LowCardinality(String),
    fault_codes Array(String),
    fault_messages Array(String),
    source_topic String,
    ingested_at DateTime64(3, 'UTC') DEFAULT now64(3)
)
ENGINE = ReplacingMergeTree(ingested_at)
PARTITION BY toYYYYMM(observed_at)
ORDER BY (robot_id, observed_at, sequence);

CREATE TABLE IF NOT EXISTS fleetos.robot_latest
(
    robot_id String,
    sequence UInt64,
    observed_at DateTime64(9, 'UTC'),
    x_m Float64,
    y_m Float64,
    heading_rad Float64,
    linear_mps Float64,
    angular_rps Float64,
    battery_percent Float32,
    operating_state LowCardinality(String),
    fault_codes Array(String),
    fault_messages Array(String),
    source_topic String,
    ingested_at DateTime64(3, 'UTC'),
    version UInt64
)
ENGINE = ReplacingMergeTree(version)
ORDER BY robot_id;

CREATE MATERIALIZED VIEW IF NOT EXISTS fleetos.robot_latest_mv
TO fleetos.robot_latest
AS
SELECT
    robot_id,
    sequence,
    observed_at,
    x_m,
    y_m,
    heading_rad,
    linear_mps,
    angular_rps,
    battery_percent,
    operating_state,
    fault_codes,
    fault_messages,
    source_topic,
    ingested_at,
    toUInt64(toUnixTimestamp64Nano(observed_at)) AS version
FROM fleetos.robot_telemetry;

CREATE VIEW IF NOT EXISTS fleetos.fleet_state
AS
SELECT
    robot_id,
    sequence,
    observed_at,
    x_m,
    y_m,
    heading_rad,
    linear_mps,
    angular_rps,
    battery_percent,
    operating_state,
    fault_codes,
    fault_messages,
    source_topic,
    ingested_at
FROM fleetos.robot_latest FINAL;
