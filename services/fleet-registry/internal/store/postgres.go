package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	fleetosv1 "github.com/yashsavle/fleet-os/gen/go/fleetos/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// Postgres implements Registry with a connection pool.
type Postgres struct {
	pool             *pgxpool.Pool
	heartbeatTimeout time.Duration
}

// NewPostgres connects to Postgres and verifies the database is reachable.
func NewPostgres(ctx context.Context, databaseURL string, heartbeatTimeout time.Duration) (*Postgres, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("create Postgres pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping Postgres: %w", err)
	}
	return &Postgres{pool: pool, heartbeatTimeout: heartbeatTimeout}, nil
}

// Close releases all database connections.
func (p *Postgres) Close() { p.pool.Close() }

// Ping verifies database readiness.
func (p *Postgres) Ping(ctx context.Context) error { return p.pool.Ping(ctx) }

// Register creates or refreshes an identity while preserving its original registration time.
func (p *Postgres) Register(
	ctx context.Context,
	robotID string,
	displayName string,
	capabilities []*fleetosv1.RobotCapability,
	now time.Time,
) (*fleetosv1.RobotRecord, error) {
	encoded, err := json.Marshal(capabilities)
	if err != nil {
		return nil, fmt.Errorf("encode capabilities: %w", err)
	}
	row := p.pool.QueryRow(ctx, `
		INSERT INTO robots (
			robot_id, display_name, capabilities, availability, operating_state,
			battery_percent, registered_at, last_heartbeat_at
		) VALUES ($1, $2, $3, 'ONLINE', 'IDLE', 100, $4, $4)
		ON CONFLICT (robot_id) DO UPDATE SET
			display_name = EXCLUDED.display_name,
			capabilities = EXCLUDED.capabilities,
			availability = 'ONLINE',
			last_heartbeat_at = EXCLUDED.last_heartbeat_at
		RETURNING robot_id, display_name, capabilities, operating_state, x_m, y_m,
			heading_rad, battery_percent, registered_at, last_heartbeat_at
	`, robotID, displayName, encoded, now)
	return p.scan(row, now)
}

// Heartbeat refreshes liveness and scheduler attributes for a registered robot.
func (p *Postgres) Heartbeat(
	ctx context.Context,
	robotID string,
	observedAt time.Time,
	state fleetosv1.RobotOperatingState,
	pose *fleetosv1.Pose2D,
	battery float32,
) (*fleetosv1.RobotRecord, error) {
	row := p.pool.QueryRow(ctx, `
		UPDATE robots SET availability = 'ONLINE', operating_state = $2,
			x_m = $3, y_m = $4, heading_rad = $5, battery_percent = $6,
			last_heartbeat_at = $7
		WHERE robot_id = $1
		RETURNING robot_id, display_name, capabilities, operating_state, x_m, y_m,
			heading_rad, battery_percent, registered_at, last_heartbeat_at
	`, robotID, stateName(state), pose.GetXM(), pose.GetYM(), pose.GetHeadingRad(), battery, observedAt)
	return p.scan(row, time.Now().UTC())
}

// Get returns one durable robot record.
func (p *Postgres) Get(ctx context.Context, robotID string, now time.Time) (*fleetosv1.RobotRecord, error) {
	row := p.pool.QueryRow(ctx, `
		SELECT robot_id, display_name, capabilities, operating_state, x_m, y_m,
			heading_rad, battery_percent, registered_at, last_heartbeat_at
		FROM robots WHERE robot_id = $1
	`, robotID)
	return p.scan(row, now)
}

// List returns all robots ordered by stable identity.
func (p *Postgres) List(ctx context.Context, now time.Time) ([]*fleetosv1.RobotRecord, error) {
	rows, err := p.pool.Query(ctx, `
		SELECT robot_id, display_name, capabilities, operating_state, x_m, y_m,
			heading_rad, battery_percent, registered_at, last_heartbeat_at
		FROM robots ORDER BY robot_id
	`)
	if err != nil {
		return nil, fmt.Errorf("list robots: %w", err)
	}
	defer rows.Close()
	records := make([]*fleetosv1.RobotRecord, 0)
	for rows.Next() {
		record, scanErr := p.scan(rows, now)
		if scanErr != nil {
			return nil, scanErr
		}
		records = append(records, record)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate robots: %w", err)
	}
	return records, nil
}

type scanner interface {
	Scan(...any) error
}

func (p *Postgres) scan(row scanner, now time.Time) (*fleetosv1.RobotRecord, error) {
	var record fleetosv1.RobotRecord
	var capabilities []byte
	var state string
	var x, y, heading float64
	var registeredAt, heartbeatAt time.Time
	if err := row.Scan(
		&record.RobotId, &record.DisplayName, &capabilities, &state, &x, &y,
		&heading, &record.BatteryPercent, &registeredAt, &heartbeatAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("scan robot: %w", err)
	}
	if err := json.Unmarshal(capabilities, &record.Capabilities); err != nil {
		return nil, fmt.Errorf("decode capabilities: %w", err)
	}
	record.OperatingState = parseState(state)
	record.Pose = &fleetosv1.Pose2D{XM: x, YM: y, HeadingRad: heading}
	record.RegisteredAt = timestamppb.New(registeredAt)
	record.LastHeartbeatAt = timestamppb.New(heartbeatAt)
	if now.Sub(heartbeatAt) <= p.heartbeatTimeout {
		record.Availability = fleetosv1.RobotAvailability_ROBOT_AVAILABILITY_ONLINE
	} else {
		record.Availability = fleetosv1.RobotAvailability_ROBOT_AVAILABILITY_OFFLINE
	}
	return &record, nil
}

func stateName(state fleetosv1.RobotOperatingState) string {
	return state.String()[len("ROBOT_OPERATING_STATE_"):]
}

func parseState(value string) fleetosv1.RobotOperatingState {
	return fleetosv1.RobotOperatingState(fleetosv1.RobotOperatingState_value["ROBOT_OPERATING_STATE_"+value])
}
