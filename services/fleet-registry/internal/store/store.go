// Package store persists the fleet registry in Postgres.
package store

import (
	"context"
	"errors"
	"time"

	fleetosv1 "github.com/yashsavle/fleet-os/gen/go/fleetos/v1"
)

// ErrNotFound indicates that a robot identity is not registered.
var ErrNotFound = errors.New("robot not found")

// Registry defines durable robot registry operations.
type Registry interface {
	Register(context.Context, string, string, []*fleetosv1.RobotCapability, time.Time) (*fleetosv1.RobotRecord, error)
	Heartbeat(context.Context, string, time.Time, fleetosv1.RobotOperatingState, *fleetosv1.Pose2D, float32) (*fleetosv1.RobotRecord, error)
	Get(context.Context, string, time.Time) (*fleetosv1.RobotRecord, error)
	List(context.Context, time.Time) ([]*fleetosv1.RobotRecord, error)
}
