import type { Robot } from "../types";

export function RobotRoster({ robots }: { robots: Robot[] }) {
  return <section className="panel roster"><div className="panel-heading"><div><span className="eyebrow">Fleet assets</span><h2>Robot roster</h2></div><span className="count-pill">{robots.length}</span></div>
    <div className="robot-list">{robots.map((robot) => <article className="robot-card" key={robot.robot_id}>
      <div className="robot-card-top"><div className="robot-avatar">{robot.robot_id.slice(-2)}</div><div><h3>{robot.display_name || robot.robot_id}</h3><span>{robot.robot_id}</span></div><i className={robot.availability.includes("ONLINE") ? "status-dot online" : "status-dot"} /></div>
      <div className="battery-row"><span>Battery</span><b>{robot.battery_percent.toFixed(0)}%</b></div><div className="battery-track"><i style={{ width: `${String(robot.battery_percent)}%` }} /></div>
      <div className="robot-meta"><span>{robot.operating_state.replace("ROBOT_OPERATING_STATE_", "")}</span><span>{robot.pose.x_m.toFixed(1)}, {robot.pose.y_m.toFixed(1)} m</span></div>
    </article>)}</div>
    {robots.length === 0 && <p className="empty-copy">Robots appear here after registration.</p>}
  </section>;
}
