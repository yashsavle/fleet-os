package store

import (
	"testing"
	"time"

	fleetosv1 "github.com/yashsavle/fleet-os/gen/go/fleetos/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestRowFromTelemetry(t *testing.T) {
	observedAt := time.Date(2026, time.July, 26, 12, 30, 0, 123456789, time.UTC)
	message := &fleetosv1.RobotTelemetry{
		RobotId:        "robot-001",
		Sequence:       42,
		ObservedAt:     timestamppb.New(observedAt),
		Pose:           &fleetosv1.Pose2D{XM: 1.25, YM: -2.5, HeadingRad: 0.75},
		Velocity:       &fleetosv1.Twist2D{LinearMps: 0.5, AngularRps: -0.1},
		BatteryPercent: 87.5,
		State:          fleetosv1.RobotOperatingState_ROBOT_OPERATING_STATE_MOVING,
		ActiveFaults: []*fleetosv1.Fault{
			{Code: "WHEEL_SLIP", Message: "left wheel slip detected"},
		},
	}

	row, err := RowFromTelemetry(message, "fleetos/v1/robots/robot-001/telemetry")
	if err != nil {
		t.Fatalf("RowFromTelemetry() error = %v", err)
	}
	if row.RobotID != "robot-001" || row.Sequence != 42 ||
		row.ObservedAt != "2026-07-26 12:30:00.123456789" {
		t.Fatalf("unexpected identity or timestamp: %+v", row)
	}
	if row.XM != 1.25 || row.LinearMPS != 0.5 || row.BatteryPercent != 87.5 {
		t.Fatalf("unexpected motion values: %+v", row)
	}
	if row.OperatingState != "ROBOT_OPERATING_STATE_MOVING" ||
		len(row.FaultCodes) != 1 || row.FaultCodes[0] != "WHEEL_SLIP" {
		t.Fatalf("unexpected state or faults: %+v", row)
	}
}

func TestRowFromTelemetryAllowsMissingOptionalMotion(t *testing.T) {
	row, err := RowFromTelemetry(&fleetosv1.RobotTelemetry{
		RobotId:    "robot-001",
		ObservedAt: timestamppb.Now(),
	}, "")
	if err != nil {
		t.Fatalf("RowFromTelemetry() error = %v", err)
	}
	if row.XM != 0 || row.LinearMPS != 0 || row.FaultCodes == nil {
		t.Fatalf("unexpected optional defaults: %+v", row)
	}
}

func TestRowFromTelemetryRejectsRequiredFields(t *testing.T) {
	tests := []struct {
		name    string
		message *fleetosv1.RobotTelemetry
	}{
		{name: "robot ID", message: &fleetosv1.RobotTelemetry{ObservedAt: timestamppb.Now()}},
		{name: "observation time", message: &fleetosv1.RobotTelemetry{RobotId: "robot-001"}},
		{
			name: "invalid observation time",
			message: &fleetosv1.RobotTelemetry{
				RobotId:    "robot-001",
				ObservedAt: &timestamppb.Timestamp{Seconds: 253402300800},
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := RowFromTelemetry(test.message, "topic"); err == nil {
				t.Fatal("RowFromTelemetry() error = nil")
			}
		})
	}
}

func TestClickHouseTimeUsesUTC(t *testing.T) {
	value := time.Date(2026, time.July, 26, 5, 0, 0, 1, time.FixedZone("offset", -7*60*60))
	if got := clickHouseTime(value); got != "2026-07-26 12:00:00.000000001" {
		t.Fatalf("clickHouseTime() = %q", got)
	}
}
