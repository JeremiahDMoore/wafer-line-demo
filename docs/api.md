# API guide

Base URL during local production mode: `http://localhost:8080`

All JSON timestamps use UTC RFC 3339 format.

## Read endpoints

### `GET /api/health`

Liveness and service identity.

### `GET /api/overview`

Returns fleet availability, active tools, active experiments, average health, rolling yield, aggregate throughput, and open-alert count.

### `GET /api/tools`

Returns every simulated tool and its recent telemetry window.

### `GET /api/tools/{toolId}`

Returns one tool or `404`.

### `GET /api/experiments`

Returns running, queued, and completed experiments.

### `GET /api/alerts`

Returns current and cleared alerts.

### `GET /api/audit?limit=20`

Returns the newest persisted audit entries in chronological order. `limit` must be between `1` and `200`.

### `GET /api/events`

Opens a server-sent event stream. Every frame contains a complete current snapshot:

```text
data: {"type":"snapshot","at":"...","payload":{"overview":{},"tools":[],"experiments":[],"alerts":[]}}
```

Complete snapshots allow clients to converge even if an intermediate frame is dropped.

## Mutation endpoints

### `POST /api/tools/{toolId}/commands`

Required header:

```text
Idempotency-Key: unique-client-generated-value
```

Body:

```json
{
  "command": "start",
  "actor": "j.moore",
  "reason": "Recipe and chamber state verified"
}
```

Supported commands:

- `start`
- `pause`
- `stop`
- `maintenance`
- `clear_fault`

Responses:

- `202 Accepted` — transition applied
- `400 Bad Request` — malformed JSON or missing idempotency key
- `404 Not Found` — unknown tool
- `409 Conflict` — transition invalid for current state

### `POST /api/experiments`

Body:

```json
{
  "name": "Contact resistance DOE",
  "recipe": "contact_chain_v2",
  "owner": "Integration Engineering",
  "priority": "high",
  "toolIds": ["LITHO-01", "ETCH-02", "MET-03"]
}
```

The server removes unknown tools and rejects a request with no valid route.

### `POST /api/demo/fault`

Portfolio-only endpoint:

```json
{
  "toolId": "ETCH-02"
}
```

The tool enters `fault`, its health score drops, a critical alert is created, the audit record is persisted, and all SSE clients receive a new snapshot.

## Error contract

```json
{
  "error": "human-readable explanation"
}
```

The machine-readable contract is available in [openapi.yaml](openapi.yaml).
