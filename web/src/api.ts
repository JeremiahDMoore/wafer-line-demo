import type {
  Alert,
  AuditEntry,
  CommandResult,
  CreateExperimentInput,
  Experiment,
  Overview,
  Tool
} from "./types";

async function request<T>(path: string, options?: RequestInit): Promise<T> {
  const response = await fetch(path, {
    ...options,
    headers: {
      "Content-Type": "application/json",
      ...options?.headers
    }
  });

  if (!response.ok) {
    const payload = (await response.json().catch(() => null)) as { error?: string } | null;
    throw new Error(payload?.error ?? `Request failed with status ${response.status}`);
  }
  return (await response.json()) as T;
}

export const api = {
  overview: () => request<Overview>("/api/overview"),
  tools: () => request<Tool[]>("/api/tools"),
  experiments: () => request<Experiment[]>("/api/experiments"),
  alerts: () => request<Alert[]>("/api/alerts"),
  audit: (limit = 20) => request<AuditEntry[]>(`/api/audit?limit=${limit}`),
  command: (toolId: string, command: string, reason: string) =>
    request<CommandResult>(`/api/tools/${toolId}/commands`, {
      method: "POST",
      headers: {
        "Idempotency-Key": crypto.randomUUID()
      },
      body: JSON.stringify({
        command,
        reason,
        actor: "portfolio.operator"
      })
    }),
  injectFault: (toolId: string) =>
    request<Tool>("/api/demo/fault", {
      method: "POST",
      body: JSON.stringify({ toolId })
    }),
  createExperiment: (input: CreateExperimentInput) =>
    request<Experiment>("/api/experiments", {
      method: "POST",
      body: JSON.stringify(input)
    })
};
