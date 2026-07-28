import { useEffect, useState } from "react";
import { api } from "../api";
import type { ConnectionState, Snapshot, StreamEvent } from "../types";

export function useFabStream() {
  const [snapshot, setSnapshot] = useState<Snapshot | null>(null);
  const [connection, setConnection] = useState<ConnectionState>("connecting");
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let active = true;
    let receivedSnapshot = false;
    const eventSource = new EventSource("/api/events");

    const hydrate = async () => {
      try {
        const [overview, tools, experiments, alerts] = await Promise.all([
          api.overview(),
          api.tools(),
          api.experiments(),
          api.alerts()
        ]);
        if (active && !receivedSnapshot) {
          setSnapshot({ overview, tools, experiments, alerts });
        }
      } catch (requestError) {
        if (active && !receivedSnapshot) {
          setError(requestError instanceof Error ? requestError.message : "Unable to load fab state");
        }
      }
    };

    const fallback = window.setTimeout(() => {
      if (!receivedSnapshot) {
        void hydrate();
      }
    }, 800);

    eventSource.onopen = () => {
      if (!active) return;
      setConnection("live");
      setError(null);
    };
    eventSource.onmessage = (message) => {
      if (!active) return;
      try {
        const event = JSON.parse(message.data) as StreamEvent;
        if (event.type === "snapshot") {
          receivedSnapshot = true;
          setSnapshot(event.payload);
          setConnection("live");
          setError(null);
        }
      } catch {
        setError("Received an unreadable telemetry frame");
      }
    };
    eventSource.onerror = () => {
      if (!active) return;
      setConnection(eventSource.readyState === EventSource.CLOSED ? "offline" : "reconnecting");
    };

    return () => {
      active = false;
      window.clearTimeout(fallback);
      eventSource.close();
    };
  }, []);

  return { snapshot, connection, error };
}
