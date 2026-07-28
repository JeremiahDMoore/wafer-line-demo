# Go learning notes

This document separates what the project demonstrates from claims about prior professional Go experience.

## Honest positioning

Suggested interview language:

> My production backend experience has been TypeScript and Node.js. I built Waferline specifically to establish practical Go fundamentals in a manufacturing-control context. I can explain every design choice and identify where the portfolio architecture would need to change for production equipment.

Do not describe this project as prior production Go experience.

## Concepts exercised

### Packages and boundaries

- `internal/domain` contains contracts without infrastructure dependencies.
- `internal/fab` owns state and behavior.
- `internal/audit` implements persistence behind an interface.
- `internal/api` adapts HTTP requests to service operations.
- `cmd/server` handles process configuration and lifecycle.

### Goroutines

`cmd/server/main.go` starts the simulator independently from the HTTP listener. Both stop through the same cancellation context.

### Context and graceful shutdown

`signal.NotifyContext` converts `SIGINT` and `SIGTERM` into cancellation. The simulator exits, and `http.Server.Shutdown` drains active requests with a deadline.

### Mutexes

`sync.RWMutex` protects shared tool, experiment, alert, and idempotency state.

Important rule followed by the service: do not perform disk or network I/O while holding the state lock.

### Channels

Each SSE subscriber receives a buffered channel. Publishing uses a non-blocking `select` so one slow client cannot stall the simulator.

### Interfaces

`fab.AuditStore` lets the service depend on behavior rather than the JSONL implementation.

### Error handling

Sentinel errors communicate expected domain failures:

- tool not found
- invalid transition
- missing idempotency key
- invalid experiment

The API translates these into appropriate HTTP statuses.

### Standard-library HTTP

The service uses `net/http`, `encoding/json`, `log/slog`, `httptest`, and `http.Server` directly.

### Tests

- Audit append and bounded reads
- Idempotent command behavior
- Invalid transition rejection
- Fault injection and recovery
- Experiment validation
- HTTP overview response
- Required idempotency header
- Experiment endpoint behavior

## What to learn next

1. Build a PostgreSQL audit implementation.
2. Add `go test -race ./...` to CI.
3. Introduce OpenTelemetry traces and metrics.
4. Implement an equipment adapter interface with a fake and one protocol-backed adapter.
5. Add durable event delivery with NATS JetStream.
6. Benchmark subscriber fan-out and snapshot allocation.
7. Add property tests for the equipment state machine.
