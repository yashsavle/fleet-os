import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fleetApi } from "../api/client";
import type { Mission } from "../types";
import { MissionBoard } from "./MissionBoard";

const mission: Mission = {
  mission_id: "mission-1",
  required_capability: "transport",
  destination: { x_m: 4, y_m: 3, heading_rad: 0 },
  state: "MISSION_STATE_ASSIGNED",
  assigned_robot_id: "robot-001",
  failure_reason: "",
};

test("dispatches and cancels missions through the API client", async () => {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const create = vi.spyOn(fleetApi, "createMission").mockResolvedValue(mission);
  const cancel = vi.spyOn(fleetApi, "cancelMission").mockResolvedValue({ ...mission, state: "MISSION_STATE_CANCELLED" });

  render(<QueryClientProvider client={client}><MissionBoard missions={[mission]} /></QueryClientProvider>);
  fireEvent.change(screen.getByLabelText("X target"), { target: { value: "8" } });
  fireEvent.change(screen.getByLabelText("Y target"), { target: { value: "5" } });
  fireEvent.click(screen.getByRole("button", { name: "Dispatch mission" }));
  await waitFor(() => { expect(create).toHaveBeenCalledWith("transport", { x_m: 8, y_m: 5, heading_rad: 0 }); });

  fireEvent.click(screen.getByRole("button", { name: "Cancel" }));
  await waitFor(() => { expect(cancel).toHaveBeenCalledWith("mission-1"); });
  vi.restoreAllMocks();
});
