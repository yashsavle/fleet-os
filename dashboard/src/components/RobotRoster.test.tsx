import { render, screen } from "@testing-library/react";
import { RobotRoster } from "./RobotRoster";

test("shows robot health details", () => {
  render(<RobotRoster robots={[{ robot_id: "robot-009", display_name: "Carrier", capabilities: [], availability: "ROBOT_AVAILABILITY_ONLINE", operating_state: "ROBOT_OPERATING_STATE_MOVING", pose: { x_m: 3, y_m: 4, heading_rad: 0 }, battery_percent: 81 }]} />);
  expect(screen.getByText("Carrier")).toBeInTheDocument();
  expect(screen.getByText("81%")).toBeInTheDocument();
  expect(screen.getByText("MOVING")).toBeInTheDocument();
});
