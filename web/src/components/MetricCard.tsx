interface MetricCardProps {
  label: string;
  value: string;
  detail: string;
  tone?: "green" | "cyan" | "amber" | "neutral";
  trend?: string;
}

export function MetricCard({
  label,
  value,
  detail,
  tone = "neutral",
  trend
}: MetricCardProps) {
  return (
    <article className={`metric-card tone-${tone}`}>
      <div className="metric-topline">
        <span>{label}</span>
        <span className="metric-glyph" aria-hidden="true" />
      </div>
      <div className="metric-value">{value}</div>
      <div className="metric-detail">
        <span>{detail}</span>
        {trend && <strong>{trend}</strong>}
      </div>
    </article>
  );
}
