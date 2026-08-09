export type Pose = { x_m: number; y_m: number; heading_rad: number };
export type Capability = { name: string; version: string };
export type Robot = {
  robot_id: string;
  display_name: string;
  capabilities: Capability[];
  availability: string;
  operating_state: string;
  pose: Pose;
  battery_percent: number;
  registered_at?: string;
  last_heartbeat_at?: string;
};
export type Mission = {
  mission_id: string;
  required_capability: string;
  destination: Pose;
  state: string;
  assigned_robot_id: string;
  created_at?: string;
  updated_at?: string;
  failure_reason: string;
};
export type FleetSnapshot = { robots: { robots: Robot[] }; missions: { missions: Mission[] } };
