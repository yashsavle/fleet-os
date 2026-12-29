import { render, screen } from "@testing-library/react";
import { FleetMap } from "./FleetMap";

test("renders robot marker and empty state", () => {
  const { rerender } = render(<FleetMap robots={[]} />);
  expect(screen.getByText("No registered robots")).toBeInTheDocument();
  rerender(<FleetMap robots={[{ robot_id: "robot-001", display_name: "Picker 1", capabilities: [], availability: "ROBOT_AVAILABILITY_ONLINE", operating_state: "ROBOT_OPERATING_STATE_IDLE", pose: { x_m: 1, y_m: 2, heading_rad: 0 }, battery_percent: 92 }]} />);
  expect(screen.getByTitle("Picker 1")).toBeInTheDocument();
});
