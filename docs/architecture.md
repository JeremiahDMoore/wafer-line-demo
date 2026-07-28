# Architecture and engineering decisions

## System objective

Waferline models the application layer between process engineers and semiconductor-fabrication equipment. The portfolio system needs to make four things easy to inspect:

1. How equipment state enters the application.
2. How state reaches every connected user interface.
3. How operator commands are validated and recorded.
4. How experiment intent is represented across multiple tools.

## Runtime topology

The application is a single Go process plus a compiled React frontend.

- `internal/fab` owns authoritative in-memory state.
- A simulator goroutine advances telemetry once per second.
- `internal/fab.Broker` broadcasts immutable snapshots over buffered channels.
- `/api/events` converts broker events into server-sent events.
- React subscribes with `EventSource` and renders each new snapshot.
- REST endpoints handle commands, experiment creation, and audit reads.
- Accepted mutations are appended to `data/audit.jsonl`.

The single-process topology is appropriate for a portfolio demonstration because it keeps the important logic visible. Package boundaries make the path to separate services clear.

## Why server-sent events

Equipment telemetry in this demonstration is overwhelmingly server-to-browser. SSE provides:

- Native browser reconnection
- Simple HTTP infrastructure
- Human-readable event frames
- Less protocol code than WebSockets
- A clean separation between streaming observations and REST mutations

WebSockets would be appropriate if the browser maintained a truly bidirectional session, sent high-frequency control frames, or required binary payloads. In a production fab, both browser transport choices would still sit above a dedicated equipment-event broker.

## Concurrency model

`fab.Service` protects tools, experiments, alerts, and idempotency results with `sync.RWMutex`.

- Reads take a read lock and return cloned slices.
- Simulation updates take a write lock.
- Network or disk I/O does not occur while the state lock is held.
- A snapshot is copied before publishing.
- Subscriber channels are buffered.
- Publishing is non-blocking, so a slow browser cannot stall equipment simulation.

The broker intentionally drops an event for a slow subscriber. The next snapshot contains complete current state, so the UI converges without needing every intermediate frame.

## Command safety and idempotency

Commands are not arbitrary strings applied directly to tools. The service uses an explicit transition table:

| Current state | Valid commands |
| --- | --- |
| `idle` | `start`, `maintenance` |
| `running` | `pause`, `stop` |
| `paused` | `start`, `stop`, `maintenance` |
| `maintenance` | `stop` |
| `fault` | `clear_fault` |

Every command requires an `Idempotency-Key`. Results are cached by that key. A repeated network request returns the original command result instead of executing the transition twice.

An accepted command records:

- Unique command identifier
- UTC timestamp
- Actor
- Resource/tool
- Previous and current state
- Operator reason
- Idempotency key

## Audit persistence

The audit store is represented by an interface and implemented as newline-delimited JSON.

JSONL is useful here because it is:

- Append-only
- Human-readable
- Easy to inspect during a demonstration
- Durable across browser refreshes and container restarts
- Replaceable without changing service behavior

A production implementation would use a transactional database with retention policy, immutable event storage, access controls, and cryptographic integrity controls.

## Equipment simulation

Each tool has a nominal telemetry profile. The simulator derives temperature, pressure, power, utilization, and throughput from:

- Tool type/profile
- Current state
- Deterministic phase variation

Deterministic variation makes the interface feel alive without producing flaky tests or unpredictable demos.

## Frontend design

The React console emphasizes hierarchy:

- Fleet health first
- Tool topology second
- Selected equipment telemetry and commands third
- Experiment queue and audit context below

Commands stay adjacent to the selected equipment state. Fault injection is visually separated and labeled as demonstration-only. Status is never encoded by color alone; every state includes text.

## Failure behavior

- Invalid transitions return HTTP `409 Conflict`.
- Missing idempotency keys return HTTP `400 Bad Request`.
- Unknown tools return HTTP `404 Not Found`.
- Invalid experiment routes are rejected server-side.
- SSE reconnects automatically in the browser.
- If streaming is delayed, the UI performs REST hydration.
- A command may succeed even if the subsequent audit disk write fails; the API returns that distinction explicitly.

That final behavior is a deliberate discussion point. A safety-critical production system would use a transactional outbox or event log so command acceptance and durable audit publication cannot diverge.

## Production evolution

```mermaid
flowchart TB
    UI[Operator console]
    GATEWAY[Authenticated API gateway]
    CMD[Command service]
    STATE[Equipment digital twin]
    BUS[(NATS / Kafka)]
    TELEMETRY[(Time-series store)]
    AUDIT[(Immutable audit store)]
    ADAPTERS[Protocol adapters]
    PLC[Safety PLC / tool controllers]

    UI --> GATEWAY
    GATEWAY --> CMD
    CMD --> BUS
    BUS --> STATE
    BUS --> AUDIT
    ADAPTERS --> BUS
    ADAPTERS <--> PLC
    BUS --> TELEMETRY
    STATE --> UI
```

The browser never replaces an equipment safety layer. Independent interlocks and controllers remain authoritative for physical safety.
