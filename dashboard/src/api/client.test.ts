import { fleetApi } from "./client";

test("uses the gateway for mission creation", async () => {
  const fetchMock = vi.spyOn(globalThis, "fetch").mockResolvedValue(new Response(JSON.stringify({ mission_id: "m-1" }), { status: 201, headers: { "Content-Type": "application/json" } }));
  await fleetApi.createMission("transport", { x_m: 2, y_m: 3, heading_rad: 0 });
  expect(fetchMock).toHaveBeenCalledWith(expect.stringContaining("/api/v1/missions"), expect.objectContaining({ method: "POST" }));
  fetchMock.mockRestore();
});
