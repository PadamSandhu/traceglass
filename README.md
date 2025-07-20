# traceglass

![Go](https://img.shields.io/badge/Go-1.22+-f97316?style=flat&logo=go&logoColor=white)
![OTLP/HTTP :4318](https://img.shields.io/badge/OTLP%2FHTTP-%3A4318-14161b?style=flat)
![Zero Collector](https://img.shields.io/badge/Zero_Collector-local_WAL-eab308?style=flat&labelColor=14161b)

It would be ridiculous to run an OpenTelemetry Collector, one or more Jaegers, and associated back ends, all on your local machine, simply to identify N+1 queries. `traceglass` listens on port 4318 for OTLP via HTTP with a JSON body, and serves up a React-based waterfall display. Configure the OTLP exporter in your application to send traces and logs to `POST /v1/traces` and `POST /v1/logs` respectively. All received data will be written out to a WAL, and any long-running or on-the-critical-path operations, and duplicate `db.statement` queries, highlighted.

![TraceGlass OTLP span waterfall and N+1 SQL diagnostics](./docs/demo.gif)

## Listening on `:4318` locally

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="./docs/architecture-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="./docs/architecture-light.svg">
  <img alt="TraceGlass Architecture" src="./docs/architecture-light.svg">
</picture>

After building and running `traceglass` listening on port 4318, generate sample traces with `make seed`:

```bash
make run
```

```bash
make seed
```

<details>
<summary>Sample OTLP/HTTP trace POST to :4318</summary>

```bash
curl -sS -X POST http://127.0.0.1:4318/v1/traces \
  -H 'Content-Type: application/json' \
  -d '{
    "resourceSpans": [{
      "resource": {"attributes": [{"key": "service.name", "value": {"stringValue": "checkout-api"}}]},
      "scopeSpans": [{
        "spans": [
          {
            "traceId": "aa11bb22cc33dd44ee55ff6677889900",
            "spanId": "1111222233334444",
            "name": "POST /v1/orders",
            "kind": 2,
            "startTimeUnixNano": "1704740000000000000",
            "endTimeUnixNano": "1704740000060000000",
            "attributes": [{"key": "http.route", "value": {"stringValue": "/v1/orders"}}],
            "status": {"code": 2, "message": "upstream inventory timeout"}
          },
          {
            "traceId": "aa11bb22cc33dd44ee55ff6677889900",
            "spanId": "2222333344445551",
            "parentSpanId": "1111222233334444",
            "name": "SELECT line_items",
            "kind": 3,
            "startTimeUnixNano": "1704740000010000000",
            "endTimeUnixNano": "1704740000015000000",
            "attributes": [{"key": "db.statement", "value": {"stringValue": "SELECT * FROM line_items WHERE sku_id = 10"}}],
            "status": {"code": 1}
          }
        ]
      }]
    }]
  }'
```

</details>

Traces, and p50, p95 and p99 response times by service, can be retrieved via `/api/traces` and `/api/services/stats`, or deleted via `DELETE /api/traces`. Since `traceglass` expects OTLP over HTTP with a JSON body, you will need to configure your exporters to use this format, for example by setting `OTEL_EXPORTER_OTLP_PROTOCOL=http/json`.

## Working on the React waterfall

To work on the React code under `web/`, you can start `traceglass` reading from an existing WAL, as well as the Vite development server. Also useful are the Go race detector and the Vitest suite:

```bash
go run ./cmd/traceglass -addr :4318 -wal traceglass.wal
cd web && npm install && npm run dev
```

```bash
go test -race ./...
cd web && npm test
```
