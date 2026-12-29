import { useQuery } from "@tanstack/react-query";
import { fleetApi } from "./api/client";
import { FleetMap } from "./components/FleetMap";
import { MissionBoard } from "./components/MissionBoard";
import { RobotRoster } from "./components/RobotRoster";
import { useFleetSocket } from "./hooks/useFleetSocket";

export function App() {
  const robots = useQuery({ queryKey: ["robots"], queryFn: fleetApi.listRobots });
  const missions = useQuery({ queryKey: ["missions"], queryFn: fleetApi.listMissions });
  const connection = useFleetSocket();
  const fleet = robots.data ?? []; const queue = missions.data ?? [];
  const online = fleet.filter((robot) => robot.availability.includes("ONLINE")).length;
  const active = queue.filter((mission) => ["MISSION_STATE_ASSIGNED", "MISSION_STATE_RUNNING"].includes(mission.state)).length;
  const averageBattery = fleet.length ? fleet.reduce((sum, robot) => sum + robot.battery_percent, 0) / fleet.length : 0;
  return <div className="app-shell"><header className="topbar"><div className="brand"><div className="brand-mark">F</div><div><strong>Fleet-OS</strong><span>Control center</span></div></div><div className={`connection ${connection}`}><i />{connection === "live" ? "Live control plane" : "Reconnecting"}</div></header>
    <main><div className="hero"><div><span className="eyebrow">Autonomous operations</span><h1>Fleet command</h1><p>Monitor robot health, spatial state, and mission flow from one typed control-plane boundary.</p></div><time>{new Date().toLocaleDateString(undefined, { weekday: "short", month: "short", day: "numeric" })}</time></div>
      {(robots.isError || missions.isError) && <div className="error-banner">The API gateway is unavailable. Live reconnection is active.</div>}
      <section className="metrics"><article><span>Online robots</span><strong>{online}<small> / {fleet.length}</small></strong><i className="metric-line cyan" /></article><article><span>Active missions</span><strong>{active}</strong><i className="metric-line violet" /></article><article><span>Average battery</span><strong>{averageBattery.toFixed(0)}<small>%</small></strong><i className="metric-line green" /></article><article><span>Platform status</span><strong className="nominal">Nominal</strong><i className="metric-line amber" /></article></section>
      <div className="dashboard-grid"><FleetMap robots={fleet} /><RobotRoster robots={fleet} /><MissionBoard missions={queue} /></div>
    </main><footer>Fleet-OS · MQTT/Protobuf fleet boundary · API gateway connected</footer></div>;
}
