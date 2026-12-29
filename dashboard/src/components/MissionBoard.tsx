import { useState, type FormEvent } from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { fleetApi } from "../api/client";
import type { Mission } from "../types";

export function MissionBoard({ missions }: { missions: Mission[] }) {
  const client = useQueryClient();
  const [destination, setDestination] = useState({ x: "6", y: "2" });
  const create = useMutation({ mutationFn: () => fleetApi.createMission("transport", { x_m: Number(destination.x), y_m: Number(destination.y), heading_rad: 0 }), onSuccess: () => { void client.invalidateQueries({ queryKey: ["missions"] }); } });
  const cancel = useMutation({ mutationFn: fleetApi.cancelMission, onSuccess: () => { void client.invalidateQueries({ queryKey: ["missions"] }); } });
  const submit = (event: FormEvent) => { event.preventDefault(); create.mutate(); };
  return <section className="panel mission-panel"><div className="panel-heading"><div><span className="eyebrow">Operations</span><h2>Mission queue</h2></div><span className="count-pill">{missions.length}</span></div>
    <form className="mission-form" onSubmit={submit}><label>X target<input aria-label="X target" value={destination.x} onChange={(event) => { setDestination((value) => ({ ...value, x: event.target.value })); }} type="number" step="0.5" /></label><label>Y target<input aria-label="Y target" value={destination.y} onChange={(event) => { setDestination((value) => ({ ...value, y: event.target.value })); }} type="number" step="0.5" /></label><button disabled={create.isPending} type="submit">{create.isPending ? "Dispatching…" : "Dispatch mission"}</button></form>
    {create.isError && <p className="form-error">Mission dispatch failed. Check gateway readiness.</p>}
    <div className="mission-list">{missions.slice(0, 6).map((mission) => <article className="mission-row" key={mission.mission_id}><div><span className={`mission-state state-${mission.state.toLowerCase().replace("mission_state_", "")}`}>{mission.state.replace("MISSION_STATE_", "")}</span><h3>{mission.required_capability}</h3><small>{mission.assigned_robot_id || "Awaiting assignment"} · target {mission.destination.x_m.toFixed(1)}, {mission.destination.y_m.toFixed(1)}</small></div>{!["MISSION_STATE_COMPLETED", "MISSION_STATE_CANCELLED", "MISSION_STATE_FAILED"].includes(mission.state) && <button className="text-button" onClick={() => { cancel.mutate(mission.mission_id); }}>Cancel</button>}</article>)}</div>
    {missions.length === 0 && <p className="empty-copy">No missions yet. Dispatch the first transport job.</p>}
  </section>;
}
