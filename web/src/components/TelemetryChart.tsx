import type { TelemetryPoint } from "../types";

interface Series {
  key: keyof Pick<TelemetryPoint, "temperatureC" | "pressureMTorr" | "utilizationPct">;
  label: string;
  className: string;
  value: (point: TelemetryPoint) => number;
}

const series: Series[] = [
  {
    key: "temperatureC",
    label: "Temperature",
    className: "chart-green",
    value: (point) => point.temperatureC
  },
  {
    key: "pressureMTorr",
    label: "Pressure",
    className: "chart-cyan",
    value: (point) => point.pressureMTorr
  },
  {
    key: "utilizationPct",
    label: "Utilization",
    className: "chart-amber",
    value: (point) => point.utilizationPct
  }
];

function makePath(points: TelemetryPoint[], item: Series, width: number, height: number) {
  const values = points.map(item.value);
  const minimum = Math.min(...values);
  const maximum = Math.max(...values);
  const spread = Math.max(maximum - minimum, 0.001);
  const padding = 12;
  return points
    .map((point, index) => {
      const x = padding + (index / Math.max(points.length - 1, 1)) * (width - padding * 2);
      const normalized = (item.value(point) - minimum) / spread;
      const y = height - padding - normalized * (height - padding * 2);
      return `${index === 0 ? "M" : "L"} ${x.toFixed(2)} ${y.toFixed(2)}`;
    })
    .join(" ");
}

export function TelemetryChart({ points }: { points: TelemetryPoint[] }) {
  const width = 720;
  const height = 240;
  if (points.length < 2) {
    return <div className="chart-empty">Waiting for telemetry frames…</div>;
  }

  return (
    <div className="telemetry-chart-wrap">
      <div className="chart-legend">
        {series.map((item) => (
          <span key={item.key} className={item.className}>
            <i /> {item.label}
          </span>
        ))}
        <small>Normalized trend / last {points.length}s</small>
      </div>
      <svg className="telemetry-chart" viewBox={`0 0 ${width} ${height}`} role="img">
        <title>Live tool telemetry trend</title>
        <defs>
          <linearGradient id="chartWash" x1="0" y1="0" x2="0" y2="1">
            <stop offset="0" stopColor="#b9f36b" stopOpacity="0.12" />
            <stop offset="1" stopColor="#b9f36b" stopOpacity="0" />
          </linearGradient>
        </defs>
        {[0, 1, 2, 3, 4].map((line) => (
          <line
            key={line}
            x1="12"
            x2={width - 12}
            y1={12 + line * 54}
            y2={12 + line * 54}
            className="chart-grid"
          />
        ))}
        <path
          d={`${makePath(points, series[0], width, height)} L ${width - 12} ${height - 12} L 12 ${height - 12} Z`}
          fill="url(#chartWash)"
        />
        {series.map((item) => (
          <path
            key={item.key}
            d={makePath(points, item, width, height)}
            className={`chart-line ${item.className}`}
          />
        ))}
      </svg>
    </div>
  );
}
