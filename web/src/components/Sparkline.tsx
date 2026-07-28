interface SparklineProps {
  values: number[];
  tone?: "green" | "cyan" | "amber" | "red";
}

export function Sparkline({ values, tone = "green" }: SparklineProps) {
  if (values.length < 2) return <div className="sparkline-placeholder" />;

  const width = 180;
  const height = 42;
  const minimum = Math.min(...values);
  const maximum = Math.max(...values);
  const spread = Math.max(maximum - minimum, 0.001);
  const path = values
    .map((value, index) => {
      const x = (index / (values.length - 1)) * width;
      const y = height - ((value - minimum) / spread) * (height - 8) - 4;
      return `${index === 0 ? "M" : "L"} ${x.toFixed(2)} ${y.toFixed(2)}`;
    })
    .join(" ");

  return (
    <svg className={`sparkline spark-${tone}`} viewBox={`0 0 ${width} ${height}`} role="img">
      <title>Recent utilization trend</title>
      <path d={`${path} L ${width} ${height} L 0 ${height} Z`} className="spark-fill" />
      <path d={path} className="spark-stroke" />
    </svg>
  );
}
