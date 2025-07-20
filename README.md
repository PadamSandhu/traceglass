# traceglass

A lightweight Go OpenTelemetry receiver and React web interface useful for identifying long-running operations, for example N+1 selects, while developing. Receives traces and log entries via OTLP over HTTP as JSON. Identifies long-running operations on the critical path, and groups similar SQL selects together based on a hash of the db.statement attribute. The React interface shows waterfalls of spans and associated logs, along with p50, p95, and p99 response times.

## Quick Start

```bash
make build
make run
```

Seed sample traces and logs from another terminal:

```bash
make seed
```

Open `http://localhost:4318`.

## Local Development

```bash
go run ./cmd/traceglass -addr :4318 -wal traceglass.wal
cd web && npm install --no-package-lock && npm run dev
```

## HTTP Routes

- `POST /v1/traces`
- `POST /v1/logs`
- `GET /api/health`
- `GET /api/traces`
- `GET /api/traces/{traceId}`
- `GET /api/services/stats`
- `DELETE /api/traces`

## Tests

```bash
go test -race ./...
cd web && npm test && npx tsc --noEmit
```

## License

MIT
