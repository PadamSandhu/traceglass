#!/usr/bin/env bash
set -euo pipefail

ENDPOINT="${TRACEGLASS_URL:-http://localhost:4318}"
NOW_NS="$(date +%s)000000000"

T1_START="$NOW_NS"
T1_END="$((NOW_NS + 84000000))"

curl -sS -X POST "${ENDPOINT}/v1/traces" \
  -H "Content-Type: application/json" \
  -d "{
    \"resourceSpans\": [
      {
        \"resource\": {\"attributes\": [{\"key\": \"service.name\", \"value\": {\"stringValue\": \"checkout-api\"}}]},
        \"scopeSpans\": [{
          \"scope\": {\"name\": \"checkout-http\"},
          \"spans\": [
            {
              \"traceId\": \"4bf92f3577b34da6a3ce929d0e0e4736\",
              \"spanId\": \"1000000000000001\",
              \"name\": \"POST /v1/orders\",
              \"kind\": 2,
              \"startTimeUnixNano\": \"${T1_START}\",
              \"endTimeUnixNano\": \"${T1_END}\",
              \"attributes\": [
                {\"key\": \"http.route\", \"value\": {\"stringValue\": \"/v1/orders\"}},
                {\"key\": \"http.method\", \"value\": {\"stringValue\": \"POST\"}},
                {\"key\": \"http.status_code\", \"value\": {\"intValue\": \"201\"}}
              ],
              \"status\": {\"code\": 1}
            },
            {
              \"traceId\": \"4bf92f3577b34da6a3ce929d0e0e4736\",
              \"spanId\": \"1000000000000002\",
              \"parentSpanId\": \"1000000000000001\",
              \"name\": \"load-cart-items\",
              \"kind\": 1,
              \"startTimeUnixNano\": \"$((NOW_NS + 4000000))\",
              \"endTimeUnixNano\": \"$((NOW_NS + 36000000))\",
              \"status\": {\"code\": 1}
            },
            {
              \"traceId\": \"4bf92f3577b34da6a3ce929d0e0e4736\",
              \"spanId\": \"1000000000000011\",
              \"parentSpanId\": \"1000000000000002\",
              \"name\": \"SELECT line_items\",
              \"kind\": 3,
              \"startTimeUnixNano\": \"$((NOW_NS + 6000000))\",
              \"endTimeUnixNano\": \"$((NOW_NS + 12000000))\",
              \"attributes\": [
                {\"key\": \"db.system\", \"value\": {\"stringValue\": \"postgresql\"}},
                {\"key\": \"db.statement\", \"value\": {\"stringValue\": \"SELECT sku, qty FROM line_items WHERE order_id = 4812 AND line_idx = 1\"}}
              ],
              \"status\": {\"code\": 1}
            },
            {
              \"traceId\": \"4bf92f3577b34da6a3ce929d0e0e4736\",
              \"spanId\": \"1000000000000012\",
              \"parentSpanId\": \"1000000000000002\",
              \"name\": \"SELECT line_items\",
              \"kind\": 3,
              \"startTimeUnixNano\": \"$((NOW_NS + 13000000))\",
              \"endTimeUnixNano\": \"$((NOW_NS + 19000000))\",
              \"attributes\": [
                {\"key\": \"db.system\", \"value\": {\"stringValue\": \"postgresql\"}},
                {\"key\": \"db.statement\", \"value\": {\"stringValue\": \"SELECT sku, qty FROM line_items WHERE order_id = 4812 AND line_idx = 2\"}}
              ],
              \"status\": {\"code\": 1}
            },
            {
              \"traceId\": \"4bf92f3577b34da6a3ce929d0e0e4736\",
              \"spanId\": \"1000000000000013\",
              \"parentSpanId\": \"1000000000000002\",
              \"name\": \"SELECT line_items\",
              \"kind\": 3,
              \"startTimeUnixNano\": \"$((NOW_NS + 20000000))\",
              \"endTimeUnixNano\": \"$((NOW_NS + 27000000))\",
              \"attributes\": [
                {\"key\": \"db.system\", \"value\": {\"stringValue\": \"postgresql\"}},
                {\"key\": \"db.statement\", \"value\": {\"stringValue\": \"SELECT sku, qty FROM line_items WHERE order_id = 4812 AND line_idx = 3\"}}
              ],
              \"status\": {\"code\": 1}
            },
            {
              \"traceId\": \"4bf92f3577b34da6a3ce929d0e0e4736\",
              \"spanId\": \"1000000000000014\",
              \"parentSpanId\": \"1000000000000002\",
              \"name\": \"SELECT line_items\",
              \"kind\": 3,
              \"startTimeUnixNano\": \"$((NOW_NS + 28000000))\",
              \"endTimeUnixNano\": \"$((NOW_NS + 34000000))\",
              \"attributes\": [
                {\"key\": \"db.system\", \"value\": {\"stringValue\": \"postgresql\"}},
                {\"key\": \"db.statement\", \"value\": {\"stringValue\": \"SELECT sku, qty FROM line_items WHERE order_id = 4812 AND line_idx = 4\"}}
              ],
              \"status\": {\"code\": 1}
            }
          ]
        }]
      },
      {
        \"resource\": {\"attributes\": [{\"key\": \"service.name\", \"value\": {\"stringValue\": \"inventory-svc\"}}]},
        \"scopeSpans\": [{
          \"scope\": {\"name\": \"inventory-grpc\"},
          \"spans\": [
            {
              \"traceId\": \"4bf92f3577b34da6a3ce929d0e0e4736\",
              \"spanId\": \"2000000000000001\",
              \"parentSpanId\": \"1000000000000001\",
              \"name\": \"POST /v1/inventory/reserve\",
              \"kind\": 2,
              \"startTimeUnixNano\": \"$((NOW_NS + 38000000))\",
              \"endTimeUnixNano\": \"$((NOW_NS + 79000000))\",
              \"attributes\": [{\"key\": \"http.route\", \"value\": {\"stringValue\": \"/v1/inventory/reserve\"}}],
              \"status\": {\"code\": 1}
            }
          ]
        }]
      }
    ]
  }" >/dev/null

curl -sS -X POST "${ENDPOINT}/v1/logs" \
  -H "Content-Type: application/json" \
  -d "{
    \"resourceLogs\": [{
      \"resource\": {\"attributes\": [{\"key\": \"service.name\", \"value\": {\"stringValue\": \"checkout-api\"}}]},
      \"scopeLogs\": [{
        \"logRecords\": [{
          \"timeUnixNano\": \"$((NOW_NS + 35000000))\",
          \"severityText\": \"WARN\",
          \"body\": {\"stringValue\": \"loaded 4 line items sequentially before inventory reserve\"},
          \"traceId\": \"4bf92f3577b34da6a3ce929d0e0e4736\",
          \"spanId\": \"1000000000000002\"
        }]
      }]
    }]
  }" >/dev/null

curl -sS -X POST "${ENDPOINT}/v1/traces" \
  -H "Content-Type: application/json" \
  -d "{
    \"resourceSpans\": [{
      \"resource\": {\"attributes\": [{\"key\": \"service.name\", \"value\": {\"stringValue\": \"ledger-worker\"}}]},
      \"scopeSpans\": [{
        \"spans\": [{
          \"traceId\": \"9c2a1b4488e01234567890abcdef1122\",
          \"spanId\": \"3000000000000001\",
          \"name\": \"settle-batch\",
          \"kind\": 5,
          \"startTimeUnixNano\": \"$((NOW_NS + 100000000))\",
          \"endTimeUnixNano\": \"$((NOW_NS + 245000000))\",
          \"attributes\": [
            {\"key\": \"db.system\", \"value\": {\"stringValue\": \"postgresql\"}},
            {\"key\": \"db.statement\", \"value\": {\"stringValue\": \"INSERT INTO ledger_entries (account_id, amount_cents) VALUES (912, 4200)\"}}
          ],
          \"status\": {\"code\": 2, \"message\": \"deadlock detected on ledger_entries\"}
        }]
      }]
    }]
  }" >/dev/null

echo "Seeded sample OTLP traces and logs to ${ENDPOINT}"
