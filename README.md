# TraceGlass

Lightweight OpenTelemetry OTLP/HTTP trace waterfall, N+1 SQL query detector, and trace-correlated log explorer written in Go and React.

## Features

- **OTLP/HTTP JSON Collector**: Accepts standard `POST /v1/traces` (`ExportTraceServiceRequest`) and `POST /v1/logs` (`ExportLogsServiceRequest`) payloads on port `4318`.
- **Critical-Path & Waterfall Engine**: Reconstructs parent-child span trees, flags clock skew and orphan spans, separates self-time from overlapping child-time, and highlights the end-to-end critical path.
- **N+1 SQL Detector**: Normalizes `db.statement` attributes (literals, positional parameters, `IN (...)` lists, and comments) into canonical SQL fingerprints and flags tight sequential query bursts under the same parent span.
- **Service Latency Histograms**: Computes per-service and per-route `p50`, `p95`, `p99`, `avg`, `max`, error rate, and N+1 hit counts.
- **Bounded Ring Store + JSONL WAL**: Keeps recent traces in memory with append-only JSONL write-ahead log persistence across restarts.
- **Zero-Dependency Node Tracer**: Includes `sdk/node-tracer.ts` for emitting spans and logs directly from TypeScript/Node services.

## Quick Start

```bash
make build
make run
```

In a separate terminal, seed sample traces and logs:

```bash
make seed
```

Open `http://localhost:4318` to inspect traces, N+1 SQL warnings, correlated logs, and service latency percentiles.

## Development

Run the Go backend and Vite dev server separately:

```bash
go run ./cmd/traceglass -addr :4318 -wal traceglass.wal
cd web && npm install --no-package-lock && npm run dev
```

Run all backend and frontend tests:

```bash
go test -race ./...
cd web && npm test && npx tsc --noEmit
```

