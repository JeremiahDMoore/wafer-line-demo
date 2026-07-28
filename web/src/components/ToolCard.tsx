import type { Tool } from "../types";
import { Sparkline } from "./Sparkline";
import { StatusPill } from "./StatusPill";

interface ToolCardProps {
  tool: Tool;
  selected: boolean;
  onSelect: (toolId: string) => void;
}

function toneFor(tool: Tool) {
  if (tool.status === "fault") return "red";
  if (tool.status === "maintenance") return "amber";
  if (tool.status === "idle" || tool.status === "paused") return "cyan";
  return "green";
}

export function ToolCard({ tool, selected, onSelect }: ToolCardProps) {
  const latest = tool.telemetry.at(-1);
  return (
    <button
      className={`tool-card ${selected ? "selected" : ""}`}
      onClick={() => onSelect(tool.id)}
      aria-pressed={selected}
    >
      <div className="tool-card-header">
        <div>
          <span className="tool-id">{tool.id}</span>
          <h3>{tool.name}</h3>
        </div>
        <StatusPill status={tool.status} />
      </div>

      <div className="tool-meta">
        <span>{tool.type}</span>
        <span>{tool.bay}</span>
      </div>

      <Sparkline
        values={tool.telemetry.map((point) => point.utilizationPct)}
        tone={toneFor(tool)}
      />

      <div className="tool-kpis">
        <div>
          <span>Utilization</span>
          <strong>{latest?.utilizationPct.toFixed(0) ?? "—"}%</strong>
        </div>
        <div>
          <span>Throughput</span>
          <strong>{latest?.throughputWPH.toFixed(0) ?? "—"} wph</strong>
        </div>
        <div>
          <span>Health</span>
          <strong>{tool.healthScore}</strong>
        </div>
      </div>

      <div className="tool-lot">
        <span>{tool.currentLot || "No lot assigned"}</span>
        <span>{tool.recipe || "Recipe pending"}</span>
      </div>
    </button>
  );
}
