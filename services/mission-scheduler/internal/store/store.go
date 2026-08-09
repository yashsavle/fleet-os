// Package store persists missions and assignment decisions in Postgres.
package store

import (
	"context"
	"errors"
	"time"

	fleetosv1 "github.com/yashsavle/fleet-os/gen/go/fleetos/v1"
)

// ErrNotFound indicates a missing mission.
var ErrNotFound = errors.New("mission not found")

// ErrTerminal indicates an invalid transition from a terminal state.
var ErrTerminal = errors.New("mission is terminal")

// Missions defines durable scheduler operations.
type Missions interface {
	Create(context.Context, string, string, *fleetosv1.Pose2D, time.Time) (*fleetosv1.Mission, error)
	Get(context.Context, string) (*fleetosv1.Mission, error)
	List(context.Context) ([]*fleetosv1.Mission, error)
	Cancel(context.Context, string, time.Time) (*fleetosv1.Mission, error)
}
