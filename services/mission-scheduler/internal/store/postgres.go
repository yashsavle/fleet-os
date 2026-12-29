package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	fleetosv1 "github.com/yashsavle/fleet-os/gen/go/fleetos/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// Postgres implements transactional mission queueing and assignment.
type Postgres struct{ pool *pgxpool.Pool }

// NewPostgres connects to the control-plane database.
func NewPostgres(ctx context.Context, databaseURL string) (*Postgres, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("create Postgres pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping Postgres: %w", err)
	}
	return &Postgres{pool: pool}, nil
}

// Close releases database connections.
func (p *Postgres) Close() { p.pool.Close() }

// Ping verifies database readiness.
func (p *Postgres) Ping(ctx context.Context) error { return p.pool.Ping(ctx) }

// Create queues a mission and atomically assigns the best available capable robot when possible.
func (p *Postgres) Create(ctx context.Context, missionID, capability string, destination *fleetosv1.Pose2D, now time.Time) (*fleetosv1.Mission, error) {
	tx, err := p.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return nil, fmt.Errorf("begin mission transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var robotID string
	err = tx.QueryRow(ctx, `
		SELECT robot_id FROM robots
		WHERE availability = 'ONLINE' AND operating_state = 'IDLE'
		  AND last_heartbeat_at > now() - interval '5 seconds'
		  AND NOT EXISTS (SELECT 1 FROM missions WHERE assigned_robot_id=robots.robot_id
		                  AND state IN ('ASSIGNED','RUNNING'))
		  AND capabilities @> jsonb_build_array(jsonb_build_object('name', $1::text))
		ORDER BY battery_percent DESC,
			sqrt(power(x_m - $2, 2) + power(y_m - $3, 2)) ASC,
			robot_id ASC
		FOR UPDATE SKIP LOCKED LIMIT 1
	`, capability, destination.GetXM(), destination.GetYM()).Scan(&robotID)
	state := "QUEUED"
	var assigned any
	if err == nil {
		state, assigned = "ASSIGNED", robotID
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("select robot: %w", err)
	}
	row := tx.QueryRow(ctx, `
		INSERT INTO missions (mission_id, required_capability, destination_x_m, destination_y_m,
			destination_heading_rad, state, assigned_robot_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $8)
		RETURNING mission_id::text, required_capability, destination_x_m, destination_y_m,
			destination_heading_rad, state, COALESCE(assigned_robot_id, ''), failure_reason,
			created_at, updated_at
	`, missionID, capability, destination.GetXM(), destination.GetYM(), destination.GetHeadingRad(), state, assigned, now)
	mission, err := scanMission(row)
	if err != nil {
		return nil, err
	}
	_, err = tx.Exec(ctx, `INSERT INTO mission_events
		(mission_id, previous_state, next_state, robot_id, occurred_at)
		VALUES ($1, NULL, $2, $3, $4)`, missionID, state, assigned, now)
	if err != nil {
		return nil, fmt.Errorf("insert mission event: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit mission: %w", err)
	}
	return mission, nil
}

// Get returns one mission.
func (p *Postgres) Get(ctx context.Context, missionID string) (*fleetosv1.Mission, error) {
	return scanMission(p.pool.QueryRow(ctx, missionSelect+" WHERE mission_id = $1", missionID))
}

// List returns mission history ordered newest first.
func (p *Postgres) List(ctx context.Context) ([]*fleetosv1.Mission, error) {
	rows, err := p.pool.Query(ctx, missionSelect+" ORDER BY created_at DESC, mission_id")
	if err != nil {
		return nil, fmt.Errorf("list missions: %w", err)
	}
	defer rows.Close()
	missions := make([]*fleetosv1.Mission, 0)
	for rows.Next() {
		mission, scanErr := scanMission(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		missions = append(missions, mission)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate missions: %w", err)
	}
	return missions, nil
}

// Cancel transitions a non-terminal mission and records an event atomically.
func (p *Postgres) Cancel(ctx context.Context, missionID string, now time.Time) (*fleetosv1.Mission, error) {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin cancellation: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var previous string
	err = tx.QueryRow(ctx, "SELECT state FROM missions WHERE mission_id = $1 FOR UPDATE", missionID).Scan(&previous)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("load mission state: %w", err)
	}
	if previous == "COMPLETED" || previous == "FAILED" || previous == "CANCELLED" {
		return nil, ErrTerminal
	}
	row := tx.QueryRow(ctx, `UPDATE missions SET state = 'CANCELLED', updated_at = $2
		WHERE mission_id = $1 RETURNING mission_id::text, required_capability, destination_x_m,
		destination_y_m, destination_heading_rad, state, COALESCE(assigned_robot_id, ''),
		failure_reason, created_at, updated_at`, missionID, now)
	mission, err := scanMission(row)
	if err != nil {
		return nil, err
	}
	_, err = tx.Exec(ctx, `INSERT INTO mission_events
		(mission_id, previous_state, next_state, robot_id, occurred_at)
		VALUES ($1, $2, 'CANCELLED', NULLIF($3, ''), $4)`, missionID, previous, mission.GetAssignedRobotId(), now)
	if err != nil {
		return nil, fmt.Errorf("insert cancellation event: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit cancellation: %w", err)
	}
	return mission, nil
}

const missionSelect = `SELECT mission_id::text, required_capability, destination_x_m,
	destination_y_m, destination_heading_rad, state, COALESCE(assigned_robot_id, ''),
	failure_reason, created_at, updated_at FROM missions`

type scanner interface{ Scan(...any) error }

func scanMission(row scanner) (*fleetosv1.Mission, error) {
	mission := &fleetosv1.Mission{Destination: &fleetosv1.Pose2D{}}
	var state string
	var createdAt, updatedAt time.Time
	err := row.Scan(&mission.MissionId, &mission.RequiredCapability, &mission.Destination.XM,
		&mission.Destination.YM, &mission.Destination.HeadingRad, &state,
		&mission.AssignedRobotId, &mission.FailureReason, &createdAt, &updatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("scan mission: %w", err)
	}
	mission.State = fleetosv1.MissionState(fleetosv1.MissionState_value["MISSION_STATE_"+state])
	mission.CreatedAt, mission.UpdatedAt = timestamppb.New(createdAt), timestamppb.New(updatedAt)
	return mission, nil
}
