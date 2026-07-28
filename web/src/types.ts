export type ToolStatus = "idle" | "running" | "paused" | "maintenance" | "fault";

export interface TelemetryPoint {
  timestamp: string;
  temperatureC: number;
  pressureMTorr: number;
  powerKW: number;
  utilizationPct: number;
  throughputWPH: number;
}

export interface Tool {
  id: string;
  name: string;
  type: string;
  bay: string;
  status: ToolStatus;
  healthScore: number;
  currentLot?: string;
  recipe?: string;
  operator?: string;
  lastMaintenance: string;
  updatedAt: string;
  telemetry: TelemetryPoint[];
}

export interface Alert {
  id: string;
  toolId: string;
  severity: "info" | "warning" | "critical";
  title: string;
  message: string;
  createdAt: string;
  active: boolean;
}

export interface Experiment {
  id: string;
  name: string;
  recipe: string;
  owner: string;
  priority: "normal" | "high" | "critical";
  status: "queued" | "running" | "complete";
  toolIds: string[];
  progressPct: number;
  createdAt: string;
  startedAt?: string;
}

export interface Overview {
  generatedAt: string;
  toolsOnline: number;
  toolsTotal: number;
  activeTools: number;
  activeExperiments: number;
  averageHealth: number;
  averageYieldPct: number;
  throughputWPH: number;
  openAlerts: number;
}

export interface Snapshot {
  overview: Overview;
  tools: Tool[];
  experiments: Experiment[];
  alerts: Alert[];
}

export interface StreamEvent {
  type: "snapshot";
  at: string;
  payload: Snapshot;
}

export interface AuditEntry {
  id: string;
  at: string;
  actor: string;
  action: string;
  resource: string;
  previousStatus?: ToolStatus;
  currentStatus?: ToolStatus;
  reason: string;
  idempotencyKey?: string;
}

export interface CommandResult {
  commandId: string;
  toolId: string;
  previousStatus: ToolStatus;
  currentStatus: ToolStatus;
  accepted: boolean;
  message: string;
  createdAt: string;
}

export interface CreateExperimentInput {
  name: string;
  recipe: string;
  owner: string;
  priority: string;
  toolIds: string[];
}

export type ConnectionState = "connecting" | "live" | "reconnecting" | "offline";
