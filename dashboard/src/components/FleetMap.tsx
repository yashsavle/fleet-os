import type { Robot } from "../types";

export function FleetMap({ robots }: { robots: Robot[] }) {
  return <section className="panel map-panel" aria-label="Fleet map">
    <div className="panel-heading"><div><span className="eyebrow">Live topology</span><h2>Warehouse floor</h2></div><span className="map-scale">20 × 12 m</span></div>
    <div className="warehouse-map">
      <div className="aisle aisle-a" /><div className="aisle aisle-b" /><div className="dock-label">DOCK A</div><div className="dock-label dock-b">DOCK B</div>
      {robots.map((robot) => {
        const left = Math.min(92, Math.max(6, 50 + robot.pose.x_m * 3.7));
        const top = Math.min(88, Math.max(8, 50 - robot.pose.y_m * 5));
        return <div className={`robot-marker ${robot.availability.includes("OFFLINE") ? "offline" : ""}`} key={robot.robot_id} style={{ left: `${String(left)}%`, top: `${String(top)}%`, transform: `translate(-50%, -50%) rotate(${String(robot.pose.heading_rad)}rad)` }} title={robot.display_name || robot.robot_id}><span>▲</span><b>{robot.robot_id.replace("robot-", "R")}</b></div>;
      })}
      {robots.length === 0 && <div className="empty-map"><span>No registered robots</span><small>Waiting for fleet heartbeats through the gateway</small></div>}
    </div>
  </section>;
}
