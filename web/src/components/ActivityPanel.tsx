import type { Alert, AuditEntry } from "../types";

interface ActivityPanelProps {
  alerts: Alert[];
  audit: AuditEntry[];
}

function relativeTime(value: string) {
  const elapsed = Date.now() - new Date(value).getTime();
  if (elapsed < 60_000) return "now";
  if (elapsed < 3_600_000) return `${Math.floor(elapsed / 60_000)}m`;
  return `${Math.floor(elapsed / 3_600_000)}h`;
}

export function ActivityPanel({ alerts, audit }: ActivityPanelProps) {
  const activeAlerts = alerts.filter((alert) => alert.active);
  const latestAudit = [...audit].reverse().slice(0, 6);

  return (
    <section className="panel activity-panel">
      <div className="panel-heading inline">
        <div>
          <span className="eyebrow">Traceability</span>
          <h2>Alerts + audit</h2>
        </div>
        <span className="event-count">{activeAlerts.length + latestAudit.length} events</span>
      </div>

      <div className="activity-feed">
        {activeAlerts.map((alert) => (
          <article className={`activity-item alert-${alert.severity}`} key={alert.id}>
            <div className="activity-icon">!</div>
            <div>
              <div className="activity-title">
                <strong>{alert.title}</strong>
                <time>{relativeTime(alert.createdAt)}</time>
              </div>
              <p>{alert.message}</p>
              <span>{alert.toolId}</span>
            </div>
          </article>
        ))}

        {latestAudit.map((entry) => (
          <article className="activity-item audit-item" key={entry.id}>
            <div className="activity-icon">↳</div>
            <div>
              <div className="activity-title">
                <strong>{entry.action.replaceAll(".", " / ")}</strong>
                <time>{relativeTime(entry.at)}</time>
              </div>
              <p>{entry.reason}</p>
              <span>
                {entry.actor} · {entry.resource}
              </span>
            </div>
          </article>
        ))}

        {activeAlerts.length === 0 && latestAudit.length === 0 && (
          <div className="activity-empty">No operator actions recorded yet.</div>
        )}
      </div>
    </section>
  );
}
