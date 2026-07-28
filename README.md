# Waferline

**A real-time fab operations console built with Go, React, and TypeScript.**

Waferline is a portfolio project that models the central software surface of a programmable semiconductor fab. It gives process engineers one place to monitor equipment, inspect live telemetry, orchestrate experiments, issue guarded commands, recover from faults, and review an append-only audit trail.

The equipment is simulated. The software behaviors are intentionally production-minded.

## Why this project exists

This project was built to demonstrate the fundamentals behind software that connects process engineers, physical tools, workflows, and experimental data.

| Product need | Demonstrated here |
| --- | --- |
| Monitor physical hardware in real time | Concurrent Go simulator and server-sent telemetry stream |
| Control equipment safely | Explicit state machine, validated transitions, operator reason, idempotency keys |
| Build tools for process engineers | Data-dense React console with tool, recipe, lot, experiment, and alert context |
| Own features across the stack | Go API, persistence, streaming, React UI, tests, Docker, and CI |
| Orchestrate physical experiments | Multi-tool experiment composer and live run queue |
| Make the fab observable | Health, throughput, utilization, yield, alerts, structured logs, and audit records |
| Iterate without hiding failure modes | Demo fault injection and a visible recovery workflow |

## Product highlights

- Live telemetry for lithography, deposition, etch, wet-process, and metrology tools
- Responsive equipment topology with recent utilization trends
- Detailed temperature, pressure, power, utilization, and throughput views
- Start, pause, safe-stop, maintenance, and fault-reset commands
- Required `Idempotency-Key` on every equipment command
- Append-only JSONL audit trail with actor, reason, state transition, and timestamp
- Process-experiment composer with server-side tool validation
- Simulated interlock fault and operator-controlled recovery
- Server-sent events with non-blocking fan-out to connected consoles
- Graceful shutdown, structured request logs, API tests, service tests, Docker, and CI
- Accessible, responsive UI with reduced-motion support

## Architecture

```mermaid
flowchart LR
    UI[React + TypeScript console]
    API[Go net/http API]
    CMD[Command state machine]
    SIM[Concurrent tool simulator]
    BROKER[SSE event broker]
    AUDIT[(Append-only JSONL audit)]
    TOOLS[Simulated fab tools]

    UI -->|REST commands| API
    UI <-->|SSE snapshots| BROKER
    API --> CMD
    CMD --> TOOLS
    CMD --> AUDIT
    SIM --> TOOLS
    SIM --> BROKER
    API --> BROKER
```

The backend uses only the Go standard library. That was deliberate: reviewers can inspect the concurrency, HTTP routing, streaming, state transitions, validation, locking, and persistence behavior without framework abstractions.

Read [the architecture notes](docs/architecture.md) for the design tradeoffs and production evolution path.

## Quick start

### Prerequisites

- Go 1.22 or newer
- Node.js 22 or newer
- npm 10 or newer

### Run in development

Terminal 1:

```powershell
go run ./cmd/server
```

Terminal 2:

```powershell
cd web
npm install
npm run dev
```

Open `http://localhost:5173`. Vite proxies API and SSE traffic to the Go service on port `8080`.

### Run the production build

```powershell
cd web
npm install
npm run build
cd ..
go run ./cmd/server
```

Open `http://localhost:8080`.

### Run with Docker

```powershell
docker compose up --build
```

Open `http://localhost:8080`. Audit data persists in the `waferline-data` volume.

## High-value demo flow

1. Select **Orion Stepper** and observe the live SSE telemetry.
2. Select **Atlas Metrology**, enter an operator reason, and start the idle tool.
3. Open **Compose run**, select a process route, and queue a new experiment.
4. Select a running tool and choose **Inject demo fault**.
5. Observe the fleet KPI, critical alert, safe equipment state, and audit event update.
6. Enter a recovery reason and choose **Validate + reset**.
7. Refresh the browser and show that audit history persists.

See [the two-minute demo script](docs/demo-script.md) for a recruiter or interview walkthrough.

## API examples

Fetch the fleet:

```bash
curl http://localhost:8080/api/tools
```

Start an idle tool:

```bash
curl -X POST http://localhost:8080/api/tools/MET-03/commands \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: demo-start-met-03" \
  -d '{"command":"start","actor":"j.moore","reason":"Recipe and chamber state verified"}'
```

Stream telemetry:

```bash
curl -N http://localhost:8080/api/events
```

Read [the API documentation](docs/api.md) or import [the OpenAPI specification](docs/openapi.yaml).

## Go concepts demonstrated

- Goroutine-based simulation lifecycle
- Context cancellation and graceful HTTP shutdown
- `sync.RWMutex` for shared equipment state
- Buffered channels and non-blocking subscriber fan-out
- Explicit state-transition validation
- Idempotent write semantics
- Interface-based audit dependency
- Append-only durable records
- Standard-library HTTP routing and middleware
- Table-friendly domain models with JSON contracts
- Unit and `httptest` API coverage
- Playwright coverage of the live operator workflow in a real browser

The [Go learning notes](docs/go-learning-notes.md) explain where each concept appears and how to discuss it honestly in an interview.

## Verification

```powershell
go test ./...

cd web
npm run typecheck
npm run build
npm run test:e2e
```

The local end-to-end run uses installed Google Chrome and opens it visibly. It starts a clean Go
service, verifies live SSE telemetry, pauses equipment, injects and clears a simulated fault,
queues an experiment, confirms the audit event, and closes the test service. GitHub Actions runs
the same workflow with its isolated Chromium installation before building the production binary.

## Safety model

Waferline is a simulation and must not be connected directly to physical equipment.

Even in the simulation:

- Commands are restricted by current equipment state.
- Every command requires an idempotency key.
- Commands capture an actor and operator reason.
- Faults move tools into a safe state.
- Fault reset is a separate, explicit transition.
- Every accepted command is written to the audit trail.

A production control plane would additionally require authenticated identities, role-based permissions, independent safety PLCs, signed commands, network segmentation, equipment-specific protocol adapters, redundancy, and formal hazard analysis. See [Security and Safety](SECURITY.md).

## Project structure

```text
fab2-go-project/
├── cmd/server/                 Go process entry point
├── internal/
│   ├── api/                    HTTP, SSE, middleware, static UI serving
│   ├── audit/                  Append-only JSONL persistence
│   ├── domain/                 Shared fab domain contracts
│   └── fab/                    Simulator, state machine, orchestration
├── web/
│   └── src/
│       ├── components/         Operator-focused React surfaces
│       ├── hooks/              SSE connection lifecycle
│       ├── api.ts              Typed write/read client
│       └── types.ts            Frontend API contracts
├── docs/                       Architecture, API, demo, and learning notes
├── Dockerfile
├── docker-compose.yml
└── .github/workflows/ci.yml
```

## Known limitations and next steps

This portfolio version favors clarity over infrastructure volume. The next production steps would be:

- PostgreSQL or time-series storage for durable telemetry
- NATS or Kafka for equipment events and replay
- OAuth/OIDC, RBAC, and signed command authorization
- WebSocket or broker-backed gateway for bidirectional equipment sessions
- Equipment protocol adapters behind stable interfaces
- OpenTelemetry metrics, traces, and SLOs
- Recipe versioning, approval workflow, and run-to-run comparison
- Statistical process control and richer experimental analysis

## Author

Jeremiah Moore  
[GitHub](https://github.com/JeremiahDMoore) · [LinkedIn](https://www.linkedin.com/in/jeremiah-moore-developer/) · [Portfolio](https://jeremiahdmoore.github.io/portfolio/)
