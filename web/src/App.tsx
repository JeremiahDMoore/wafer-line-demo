import { useCallback, useEffect, useMemo, useState } from "react";
import { api } from "./api";
import { ActivityPanel } from "./components/ActivityPanel";
import { ExperimentComposer } from "./components/ExperimentComposer";
import { ExperimentQueue } from "./components/ExperimentQueue";
import { Header } from "./components/Header";
import { MetricCard } from "./components/MetricCard";
import { TelemetryPanel } from "./components/TelemetryPanel";
import { Toast } from "./components/Toast";
import { ToolCard } from "./components/ToolCard";
import { useFabStream } from "./hooks/useFabStream";
import type { AuditEntry, CreateExperimentInput } from "./types";

interface ToastState {
  message: string;
  tone: "success" | "error";
}

function App() {
  const { snapshot, connection, error } = useFabStream();
  const [now, setNow] = useState(new Date());
  const [selectedToolId, setSelectedToolId] = useState("LITHO-01");
  const [audit, setAudit] = useState<AuditEntry[]>([]);
  const [commandPending, setCommandPending] = useState(false);
  const [composerOpen, setComposerOpen] = useState(false);
  const [toast, setToast] = useState<ToastState | null>(null);

  const refreshAudit = useCallback(async () => {
    try {
      setAudit(await api.audit(30));
    } catch {
      // The SSE view remains useful if persistence is temporarily unavailable.
    }
  }, []);

  useEffect(() => {
    const clock = window.setInterval(() => setNow(new Date()), 1000);
    void refreshAudit();
    const auditRefresh = window.setInterval(() => void refreshAudit(), 8000);
    return () => {
      window.clearInterval(clock);
      window.clearInterval(auditRefresh);
    };
  }, [refreshAudit]);

  useEffect(() => {
    if (!toast) return;
    const timeout = window.setTimeout(() => setToast(null), 4500);
    return () => window.clearTimeout(timeout);
  }, [toast]);

  const selectedTool = useMemo(() => {
    if (!snapshot) return null;
    return (
      snapshot.tools.find((tool) => tool.id === selectedToolId) ??
      snapshot.tools.find((tool) => tool.status === "running") ??
      snapshot.tools[0]
    );
  }, [selectedToolId, snapshot]);

  const runCommand = async (command: string, reason: string) => {
    if (!selectedTool) return;
    setCommandPending(true);
    try {
      const result = await api.command(selectedTool.id, command, reason);
      setToast({
        tone: "success",
        message: `${selectedTool.id}: ${result.currentStatus.replace("_", " ")}`
      });
      await refreshAudit();
    } catch (commandError) {
      setToast({
        tone: "error",
        message: commandError instanceof Error ? commandError.message : "Command rejected"
      });
    } finally {
      setCommandPending(false);
    }
  };

  const injectFault = async () => {
    if (!selectedTool) return;
    setCommandPending(true);
    try {
      await api.injectFault(selectedTool.id);
      setToast({
        tone: "error",
        message: `${selectedTool.id}: demo interlock opened`
      });
      await refreshAudit();
    } catch (faultError) {
      setToast({
        tone: "error",
        message: faultError instanceof Error ? faultError.message : "Fault injection failed"
      });
    } finally {
      setCommandPending(false);
    }
  };

  const createExperiment = async (input: CreateExperimentInput) => {
    setCommandPending(true);
    try {
      const experiment = await api.createExperiment(input);
      setComposerOpen(false);
      setToast({ tone: "success", message: `${experiment.id}: entered the run queue` });
      await refreshAudit();
    } catch (experimentError) {
      setToast({
        tone: "error",
        message:
          experimentError instanceof Error ? experimentError.message : "Experiment was rejected"
      });
    } finally {
      setCommandPending(false);
    }
  };

  return (
    <div className="app-shell">
      <Header connection={connection} now={now} onCompose={() => setComposerOpen(true)} />

      <main>
        <section className="mission-strip">
          <div>
            <span className="eyebrow">Fab software / physical systems</span>
            <h1>A calm surface for a complex fab.</h1>
            <p>
              Live equipment state, process experiments and operator actions—one traceable
              control plane from sensor to decision.
            </p>
          </div>
          <div className="mission-tags" aria-label="Architecture highlights">
            <span>Go control API</span>
            <span>SSE telemetry</span>
            <span>React + TypeScript</span>
            <span>Audit persistence</span>
          </div>
        </section>

        {error && (
          <div className="system-banner" role="alert">
            <strong>Telemetry fallback active.</strong>
            <span>{error}</span>
          </div>
        )}

        {!snapshot ? (
          <section className="loading-state">
            <div className="wafer-loader">
              <span />
              <span />
              <span />
            </div>
            <div>
              <strong>Synchronizing fab state</strong>
              <p>Opening the server-sent event channel and validating tool snapshots…</p>
            </div>
          </section>
        ) : (
          <>
            <section className="metrics-grid" aria-label="Fab overview">
              <MetricCard
                label="Fleet availability"
                value={`${snapshot.overview.toolsOnline}/${snapshot.overview.toolsTotal}`}
                detail="tools responding"
                trend={`${snapshot.overview.averageHealth} health`}
                tone="green"
              />
              <MetricCard
                label="Line throughput"
                value={`${snapshot.overview.throughputWPH.toFixed(0)}`}
                detail="wafers / hour"
                trend="+4.8%"
                tone="cyan"
              />
              <MetricCard
                label="Rolling yield"
                value={`${snapshot.overview.averageYieldPct.toFixed(2)}%`}
                detail="simulated pilot line"
                trend="+0.12%"
                tone="green"
              />
              <MetricCard
                label="Active experiments"
                value={`${snapshot.overview.activeExperiments}`}
                detail={`${snapshot.overview.activeTools} tools processing`}
                trend={
                  snapshot.overview.openAlerts
                    ? `${snapshot.overview.openAlerts} alert`
                    : "nominal"
                }
                tone={snapshot.overview.openAlerts ? "amber" : "neutral"}
              />
            </section>

            <section className="workspace-grid">
              <section className="panel fleet-panel">
                <div className="panel-heading inline">
                  <div>
                    <span className="eyebrow">Equipment topology</span>
                    <h2>Live tool fleet</h2>
                    <p>Select a tool to inspect telemetry and issue a controlled command.</p>
                  </div>
                  <div className="fleet-summary">
                    <span className="live-signal" />
                    {snapshot.overview.activeTools} processing
                  </div>
                </div>
                <div className="tool-grid">
                  {snapshot.tools.map((tool) => (
                    <ToolCard
                      key={tool.id}
                      tool={tool}
                      selected={selectedTool?.id === tool.id}
                      onSelect={setSelectedToolId}
                    />
                  ))}
                </div>
              </section>

              {selectedTool && (
                <TelemetryPanel
                  tool={selectedTool}
                  pending={commandPending}
                  onCommand={runCommand}
                  onInjectFault={injectFault}
                />
              )}
            </section>

            <section className="lower-grid">
              <ExperimentQueue
                experiments={snapshot.experiments}
                tools={snapshot.tools}
                onCompose={() => setComposerOpen(true)}
              />
              <ActivityPanel alerts={snapshot.alerts} audit={audit} />
            </section>
          </>
        )}
      </main>

      <footer>
        <div>
          <strong>WAFERLINE</strong>
          <span>Portfolio simulation · no physical equipment is connected</span>
        </div>
        <div>
          <span>Go stdlib</span>
          <span>Concurrent state</span>
          <span>Idempotent commands</span>
          <span>JSONL audit trail</span>
        </div>
      </footer>

      <ExperimentComposer
        tools={snapshot?.tools ?? []}
        open={composerOpen}
        pending={commandPending}
        onClose={() => setComposerOpen(false)}
        onCreate={createExperiment}
      />
      {toast && <Toast {...toast} onClose={() => setToast(null)} />}
    </div>
  );
}

export default App;
