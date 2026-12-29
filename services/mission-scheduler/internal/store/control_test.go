package store

import (
	"math"
	"testing"
)

func TestSteer(t *testing.T) {
	for _, tc := range []struct {
		x, y, h, target, speed, turn float64
		arrived                      bool
	}{
		{2, 0, 0, 0, .8, 0, false}, {0, 1, 0, 0, 0, 2, false}, {0, 0, 0, -2, 0, -2, false}, {0, 0, math.Pi, -math.Pi, 0, 0, true},
	} {
		cmd, done := steer(tc.x, tc.y, tc.h, tc.target)
		if done != tc.arrived || cmd.GetVelocity().GetLinearMps() != tc.speed || cmd.GetVelocity().GetAngularRps() != tc.turn || (cmd.GetStop() != nil) != done {
			t.Errorf("%+v: %v", tc, cmd)
		}
	}
}
