// Package store converts telemetry into ClickHouse rows and persists batches.
package store

import (
	"fmt"
	"time"

	fleetosv1 "github.com/yashsavle/fleet-os/gen/go/fleetos/v1"
)

// TelemetryRow is the JSONEachRow representation of one telemetry observation.
type TelemetryRow struct {
	RobotID        string   `json:"robot_id"`
	Sequence       uint64   `json:"sequence"`
	ObservedAt     string   `json:"observed_at"`
	XM             float64  `json:"x_m"`
	YM             float64  `json:"y_m"`
	HeadingRad     float64  `json:"heading_rad"`
	LinearMPS      float64  `json:"linear_mps"`
	AngularRPS     float64  `json:"angular_rps"`
	BatteryPercent float32  `json:"battery_percent"`
	OperatingState string   `json:"operating_state"`
	FaultCodes     []string `json:"fault_codes"`
	FaultMessages  []string `json:"fault_messages"`
	SourceTopic    string   `json:"source_topic"`
}

// RowFromTelemetry validates required fields and flattens a Protobuf message.
func RowFromTelemetry(message *fleetosv1.RobotTelemetry, sourceTopic string) (TelemetryRow, error) {
	if message.GetRobotId() == "" {
		return TelemetryRow{}, fmt.Errorf("robot_id must be non-empty")
	}
	if message.GetObservedAt() == nil {
		return TelemetryRow{}, fmt.Errorf("observed_at must be present")
	}
	observedAt := message.GetObservedAt().AsTime()
	if err := message.GetObservedAt().CheckValid(); err != nil {
		return TelemetryRow{}, fmt.Errorf("observed_at: %w", err)
	}

	faultCodes := make([]string, 0, len(message.GetActiveFaults()))
	faultMessages := make([]string, 0, len(message.GetActiveFaults()))
	for _, fault := range message.GetActiveFaults() {
		faultCodes = append(faultCodes, fault.GetCode())
		faultMessages = append(faultMessages, fault.GetMessage())
	}

	return TelemetryRow{
		RobotID:        message.GetRobotId(),
		Sequence:       message.GetSequence(),
		ObservedAt:     clickHouseTime(observedAt),
		XM:             message.GetPose().GetXM(),
		YM:             message.GetPose().GetYM(),
		HeadingRad:     message.GetPose().GetHeadingRad(),
		LinearMPS:      message.GetVelocity().GetLinearMps(),
		AngularRPS:     message.GetVelocity().GetAngularRps(),
		BatteryPercent: message.GetBatteryPercent(),
		OperatingState: message.GetState().String(),
		FaultCodes:     faultCodes,
		FaultMessages:  faultMessages,
		SourceTopic:    sourceTopic,
	}, nil
}

// clickHouseTime is kept here so tests can assert the exact nanosecond format.
func clickHouseTime(value time.Time) string {
	return value.UTC().Format("2006-01-02 15:04:05.999999999")
}
