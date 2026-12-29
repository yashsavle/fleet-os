package store

import (
	"context"
	"math"
	"time"

	"github.com/google/uuid"
	v1 "github.com/yashsavle/fleet-os/gen/go/fleetos/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func steer(dx, dy, heading, target float64) (*v1.RobotCommand, bool) {
	distance := math.Hypot(dx, dy)
	if distance > 0.06 {
		target = math.Atan2(dy, dx)
	}
	turn := math.Remainder(target-heading, 2*math.Pi)
	cmd := &v1.RobotCommand{CommandId: uuid.NewString(), IssuedAt: timestamppb.Now()}
	if distance <= 0.06 && math.Abs(turn) <= 0.06 {
		cmd.Payload = &v1.RobotCommand_Stop{Stop: &v1.StopCommand{}}
		return cmd, true
	}
	speed := 0.0
	if distance > 0.06 && math.Abs(turn) < 0.25 {
		speed = math.Min(0.8, distance*1.5)
	}
	cmd.Payload = &v1.RobotCommand_Velocity{Velocity: &v1.VelocityCommand{LinearMps: speed, AngularRps: math.Max(-2, math.Min(2, turn*2))}}
	return cmd, false
}

// Control uses observed pose and a subsequent stopped heartbeat to confirm arrival.
func (p *Postgres) Control(ctx context.Context, send func(*v1.RobotCommand) error) error {
	rows, err := p.pool.Query(ctx, `SELECT m.mission_id::text,r.robot_id,m.state,r.operating_state,
 m.destination_x_m-r.x_m,m.destination_y_m-r.y_m,r.heading_rad,m.destination_heading_rad,
 r.last_heartbeat_at,m.updated_at FROM missions m JOIN robots r ON r.robot_id=m.assigned_robot_id
 WHERE m.state IN ('ASSIGNED','RUNNING')`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id, robot, state, activity string
		var dx, dy, h, target float64
		var heartbeat, updated time.Time
		if err := rows.Scan(&id, &robot, &state, &activity, &dx, &dy, &h, &target, &heartbeat, &updated); err != nil {
			return err
		}
		cmd, arrived := steer(dx, dy, h, target)
		cmd.RobotId = robot
		next := state
		reason := ""
		switch {
		case time.Since(heartbeat) > 5*time.Second || activity == "FAULT":
			next = "FAILED"
			reason = "robot fault or heartbeat expired"
			cmd.Payload = &v1.RobotCommand_Stop{Stop: &v1.StopCommand{}}
		case state == "ASSIGNED":
			next = "RUNNING"
		case arrived && activity == "IDLE" && heartbeat.After(updated):
			next = "COMPLETED"
		}
		if err := send(cmd); err != nil {
			return err
		}
		if next != state {
			_, err := p.pool.Exec(ctx, `WITH changed AS (
 UPDATE missions SET state=$3,updated_at=now(),failure_reason=$4 WHERE mission_id=$1 AND state=$2
 RETURNING mission_id,assigned_robot_id,updated_at)
 INSERT INTO mission_events(mission_id,previous_state,next_state,robot_id,occurred_at,reason)
 SELECT mission_id,$2,$3,assigned_robot_id,updated_at,$4 FROM changed`, id, state, next, reason)
			if err != nil {
				return err
			}
		}
	}
	return rows.Err()
}
