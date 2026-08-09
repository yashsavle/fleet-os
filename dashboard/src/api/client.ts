import type { Mission, Pose, Robot } from "../types";

const baseUrl = (import.meta.env.VITE_API_BASE_URL as string | undefined) ?? "http://127.0.0.1:18085/api/v1";

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const headers = new Headers(init?.headers);
  headers.set("Content-Type", "application/json");
  const response = await fetch(`${baseUrl}${path}`, {
    ...init,
    headers,
  });
  if (!response.ok) throw new Error(`Fleet-OS API returned ${String(response.status)}`);
  return (await response.json()) as T;
}

export const fleetApi = {
  listRobots: async (): Promise<Robot[]> => (await request<{ robots: Robot[] }>("/robots")).robots,
  listMissions: async (): Promise<Mission[]> => (await request<{ missions: Mission[] }>("/missions")).missions,
  createMission: (requiredCapability: string, destination: Pose): Promise<Mission> => request<Mission>("/missions", { method: "POST", body: JSON.stringify({ required_capability: requiredCapability, destination }) }),
  cancelMission: (missionId: string): Promise<Mission> => request<Mission>(`/missions/${encodeURIComponent(missionId)}/cancel`, { method: "POST" }),
  websocketUrl: (): string => `${baseUrl.replace(/^http/, "ws")}/ws`,
};
