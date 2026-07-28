import { useMemo, useState } from "react";
import type { CreateExperimentInput, Tool } from "../types";

interface ExperimentComposerProps {
  tools: Tool[];
  open: boolean;
  pending: boolean;
  onClose: () => void;
  onCreate: (input: CreateExperimentInput) => Promise<void>;
}

export function ExperimentComposer({
  tools,
  open,
  pending,
  onClose,
  onCreate
}: ExperimentComposerProps) {
  const availableTools = useMemo(
    () => tools.filter((tool) => tool.status !== "fault" && tool.status !== "maintenance"),
    [tools]
  );
  const [name, setName] = useState("Contact resistance DOE");
  const [recipe, setRecipe] = useState("contact_chain_v2");
  const [owner, setOwner] = useState("Integration Engineering");
  const [priority, setPriority] = useState("normal");
  const [toolIds, setToolIds] = useState<string[]>([]);

  if (!open) return null;

  const toggleTool = (id: string) => {
    setToolIds((current) =>
      current.includes(id) ? current.filter((toolId) => toolId !== id) : [...current, id]
    );
  };

  const submit = async () => {
    await onCreate({ name, recipe, owner, priority, toolIds });
    setToolIds([]);
  };

  return (
    <div className="modal-backdrop" role="presentation" onMouseDown={onClose}>
      <section
        className="experiment-modal"
        role="dialog"
        aria-modal="true"
        aria-labelledby="composer-title"
        onMouseDown={(event) => event.stopPropagation()}
      >
        <div className="modal-header">
          <div>
            <span className="eyebrow">Process designer</span>
            <h2 id="composer-title">Compose experiment</h2>
            <p>Define intent, recipe and equipment before the run enters the audited queue.</p>
          </div>
          <button className="modal-close" onClick={onClose} aria-label="Close composer">
            ×
          </button>
        </div>

        <div className="modal-grid">
          <label className="field">
            <span>Experiment name</span>
            <input value={name} onChange={(event) => setName(event.target.value)} />
          </label>
          <label className="field">
            <span>Recipe</span>
            <input value={recipe} onChange={(event) => setRecipe(event.target.value)} />
          </label>
          <label className="field">
            <span>Owner</span>
            <input value={owner} onChange={(event) => setOwner(event.target.value)} />
          </label>
          <label className="field">
            <span>Priority</span>
            <select value={priority} onChange={(event) => setPriority(event.target.value)}>
              <option value="normal">Normal</option>
              <option value="high">High</option>
              <option value="critical">Critical</option>
            </select>
          </label>
        </div>

        <fieldset className="tool-selector">
          <legend>Process route</legend>
          <p>Select one or more available tools. The backend validates every identifier.</p>
          <div>
            {availableTools.map((tool) => (
              <label key={tool.id} className={toolIds.includes(tool.id) ? "checked" : ""}>
                <input
                  type="checkbox"
                  checked={toolIds.includes(tool.id)}
                  onChange={() => toggleTool(tool.id)}
                />
                <span className="selector-index">{toolIds.indexOf(tool.id) + 1 || "—"}</span>
                <span>
                  <strong>{tool.name}</strong>
                  <small>
                    {tool.id} · {tool.type}
                  </small>
                </span>
              </label>
            ))}
          </div>
        </fieldset>

        <div className="modal-footer">
          <div className="validation-note">
            <span>✓</span>
            Commands are validated, persisted and broadcast to every connected console.
          </div>
          <div>
            <button className="button button-ghost" onClick={onClose}>
              Cancel
            </button>
            <button
              className="button button-accent"
              disabled={pending || !name.trim() || !recipe.trim() || toolIds.length === 0}
              onClick={() => void submit()}
            >
              {pending ? "Queuing…" : "Queue experiment"}
            </button>
          </div>
        </div>
      </section>
    </div>
  );
}
