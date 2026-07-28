# Two-minute interview demo

## Opening — 15 seconds

> Waferline is a simulated fab control plane. I built it to learn Go in a domain I already understand deeply: software used by engineers and operators to control physical manufacturing workflows.

Point out that the project is not connected to equipment and that safety controllers would remain authoritative in production.

## Live state — 25 seconds

Select two tools and show that telemetry continues to move.

> The Go simulator runs concurrently and publishes complete snapshots through a non-blocking SSE broker. Each browser reconnects automatically and can recover current state without replaying every frame.

Show temperature, pressure, power, utilization, throughput, lot, and recipe context.

## Guarded command — 25 seconds

Select idle **Atlas Metrology**, enter an operator reason, and start it.

> Commands use an explicit state machine. The client must provide an idempotency key, and accepted transitions capture actor, reason, previous state, and current state in the persistent audit log.

Refresh the page and show that the audit event remains.

## Experiment orchestration — 20 seconds

Open **Compose run**, select two or three tools, and queue the experiment.

> Process engineers can define intent and route work across valid equipment. The backend validates every tool identifier and broadcasts the new queue state to all consoles.

## Failure and recovery — 25 seconds

Inject a demo fault on a running tool.

> The simulated interlock moves the tool into a safe state, degrades fleet KPIs, emits a critical alert, and disables invalid commands. Recovery is a separate explicit transition.

Enter a recovery reason and choose **Validate + reset**.

## Close — 10 seconds

> This version intentionally uses the Go standard library so the important learning is visible: goroutines, context cancellation, mutex-protected state, channels, SSE, idempotency, persistence, tests, and graceful shutdown. The README describes how I would evolve it into a broker-backed production architecture.
