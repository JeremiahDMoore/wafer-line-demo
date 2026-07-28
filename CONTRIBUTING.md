# Contributing

This is a focused portfolio project, but the repository is structured to support disciplined changes.

## Development checks

Before opening a pull request:

```powershell
go test ./...

cd web
npm run typecheck
npm run build
npm run test:e2e
```

## Design rules

- Keep physical safety separate from browser software.
- Validate state transitions on the server.
- Never execute a write twice because of a network retry.
- Do not hold the fab-state mutex during network or disk I/O.
- Keep stream events self-contained so clients can converge.
- Preserve explicit operator context for every mutation.
- Add tests for new transitions and failure modes.
- Keep simulated behavior deterministic enough for reliable demos.

## Commit scope

Prefer small commits that separate:

- Domain behavior
- API behavior
- UI behavior
- Documentation
- Mechanical formatting or dependency updates
