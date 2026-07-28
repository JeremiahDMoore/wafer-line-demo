import type { Experiment, Tool } from "../types";
import { StatusPill } from "./StatusPill";

interface ExperimentQueueProps {
  experiments: Experiment[];
  tools: Tool[];
  onCompose: () => void;
}

export function ExperimentQueue({ experiments, tools, onCompose }: ExperimentQueueProps) {
  const toolName = (id: string) => tools.find((tool) => tool.id === id)?.name ?? id;

  return (
    <section className="panel queue-panel">
      <div className="panel-heading inline">
        <div>
          <span className="eyebrow">Process orchestration</span>
          <h2>Experiment queue</h2>
        </div>
        <button className="button button-ghost compact" onClick={onCompose}>
          New run
        </button>
      </div>

      <div className="experiment-list">
        {experiments.map((experiment) => (
          <article className="experiment-row" key={experiment.id}>
            <div className="experiment-order">
              <span>{experiment.id.replace("EXP-", "")}</span>
              <i className={`priority-${experiment.priority}`} />
            </div>
            <div className="experiment-copy">
              <div>
                <h3>{experiment.name}</h3>
                <StatusPill status={experiment.status} />
              </div>
              <p>
                {experiment.recipe} · {experiment.owner}
              </p>
              <div className="tool-chips">
                {experiment.toolIds.map((id) => (
                  <span key={id}>{toolName(id)}</span>
                ))}
              </div>
            </div>
            <div className="experiment-progress">
              <strong>{experiment.progressPct}%</strong>
              <div className="progress-track">
                <span style={{ width: `${experiment.progressPct}%` }} />
              </div>
            </div>
          </article>
        ))}
      </div>
    </section>
  );
}
