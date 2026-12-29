import { useEffect, useState } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { fleetApi } from "../api/client";
import type { FleetSnapshot, Mission, Robot } from "../types";

export function useFleetSocket(): "live" | "reconnecting" {
  const queryClient = useQueryClient();
  const [status, setStatus] = useState<"live" | "reconnecting">("reconnecting");

  useEffect(() => {
    let socket: WebSocket | undefined;
    let retry: number | undefined;
    let closed = false;
    const connect = () => {
      socket = new WebSocket(fleetApi.websocketUrl());
      socket.onopen = () => { setStatus("live"); };
      socket.onmessage = (event) => {
        const snapshot = JSON.parse(String(event.data)) as FleetSnapshot;
        queryClient.setQueryData<Robot[]>(["robots"], snapshot.robots.robots);
        queryClient.setQueryData<Mission[]>(["missions"], snapshot.missions.missions);
      };
      socket.onclose = () => {
        setStatus("reconnecting");
        if (!closed) retry = window.setTimeout(connect, 1500);
      };
    };
    connect();
    return () => { closed = true; socket?.close(); if (retry !== undefined) window.clearTimeout(retry); };
  }, [queryClient]);
  return status;
}
