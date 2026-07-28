import type { ToolStatus } from "../types";

export function StatusPill({ status }: { status: ToolStatus | string }) {
  return (
    <span className={`status-pill status-${status}`}>
      <span />
      {status}
    </span>
  );
}
