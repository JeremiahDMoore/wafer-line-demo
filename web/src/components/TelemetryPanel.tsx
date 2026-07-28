import { useEffect, useState } from "react";
import type { Tool } from "../types";
import { StatusPill } from "./StatusPill";
import { TelemetryChart } from "./TelemetryChart";

interface TelemetryPanelProps {
  tool: Tool;
  pending: boolean;
  onCommand: (command: string, reason: string) => Promise<void>;
  onInjectFault: () => Promise<void>;
}

const commandsByStatus: Record<Tool["status"], string[]> = {
  idle: ["start", "maintenance"],
  running: ["pause", "stop"],
  paused: ["start", "stop", "maintenance"],
  maintenance: ["stop"],
  fault: ["clear_fault"]
};

const commandLabels: Record<string, string> = {
  start: "Start process",
  pause: "Pause",
  stop: "Safe stop",
  maintenance: "Maintenance",
  clear_fault: "Validate + reset"
};

export function TelemetryPanel({
  tool,
  pending,
  onCommand,
  onInjectFault
}: TelemetryPanelProps) {
  const [reason, setReason] = useState("Operator-reviewed command from portfolio console");
  const latest = tool.telemetry.at(-1);

  useEffect(() => {
    setReason("Operator-reviewed command from portfolio console");
  }, [tool.id]);

  return (
    <section className="panel telemetry-panel">
      <div className="panel-heading">
        <div>
          <span className="eyebrow">Selected equipment</span>
          <h2>{tool.name}</h2>
          <p>
            {tool.id} · {tool.bay}
          </p>
        </div>
        <div className="selected-health">
          <StatusPill status={tool.status} />
          <strong>{tool.healthScore}</strong>
          <span>health</span>
        </div>
      </div>

      <div className="telemetry-readout">
        <div>
          <span>Temperature</span>
          <strong>{latest?.temperatureC.toFixed(1) ?? "—"}°C</strong>
        </div>
        <div>
          <span>Pressure</span>
          <strong>{latest?.pressureMTorr.toFixed(1) ?? "—"} mTorr</strong>
        </div>
        <div>
          <span>Power</span>
          <strong>{latest?.powerKW.toFixed(1) ?? "—"} kW</strong>
        </div>
        <div>
          <span>Output</span>
          <strong>{latest?.throughputWPH.toFixed(0) ?? "—"} wph</strong>
        </div>
      </div>

      <TelemetryChart points={tool.telemetry} />

      <div className="process-context">
        <div>
          <span>Active lot</span>
          <strong>{tool.currentLot || "Unassigned"}</strong>
        </div>
        <div>
          <span>Recipe</span>
          <strong>{tool.recipe || "None loaded"}</strong>
        </div>
        <div>
          <span>Operator</span>
          <strong>{tool.operator || "Unassigned"}</strong>
        </div>
      </div>

      <div className="command-zone">
        <div className="command-zone-title">
          <div>
            <span className="eyebrow">Controlled action</span>
            <h3>Command interlock</h3>
          </div>
          <span className="safety-label">Audited + idempotent</span>
        </div>
        <label className="field">
          <span>Reason / operator note</span>
          <input value={reason} onChange={(event) => setReason(event.target.value)} />
        </label>
        <div className="command-buttons">
          {commandsByStatus[tool.status].map((command) => (
            <button
              key={command}
              className={`button ${command === "clear_fault" ? "button-warning" : "button-primary"}`}
              disabled={pending || reason.trim().length < 8}
              onClick={() => void onCommand(command, reason)}
            >
              {pending ? "Writing…" : commandLabels[command]}
            </button>
          ))}
          {tool.status !== "fault" && (
            <button
              className="button button-ghost danger-text"
              disabled={pending}
              onClick={() => void onInjectFault()}
              title="Portfolio-only simulation endpoint"
            >
              Inject demo fault
            </button>
          )}
        </div>
      </div>
    </section>
  );
}
