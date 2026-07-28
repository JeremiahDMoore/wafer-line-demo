# Security and safety

## Scope

Waferline is a portfolio simulation. It is not approved for connection to physical equipment, manufacturing networks, safety systems, or production data.

## Demonstrated controls

- Explicit equipment state transitions
- Required command idempotency keys
- Operator identity and reason fields
- Append-only audit records
- Separate fault and recovery transitions
- Input size limits and strict JSON decoding
- Security response headers
- Same-origin browser API access
- Restrictive content security and browser permissions policies
- Owner-only runtime data permissions
- Server-side experiment-route validation
- Graceful shutdown

## Controls required before real equipment use

- Independent safety PLCs and hardwired interlocks
- Formal hazard analysis and safety validation
- Authenticated identities with short-lived credentials
- Role-based and attribute-based command authorization
- Multi-party approval for high-risk actions
- Mutual TLS and network segmentation
- Signed commands and replay protection
- Durable transactional event storage
- Redundant command and telemetry paths
- Equipment-specific protocol gateways
- Rate limiting and denial-of-service controls
- Secrets management
- Vulnerability scanning and dependency policy
- OpenTelemetry, alerting, SLOs, and incident response
- Change control, recipe version approval, and rollback plans

## Reporting

For a security issue in this portfolio repository, contact:

`jdmenterprises@gmail.com`

Do not include sensitive production information in a report.
