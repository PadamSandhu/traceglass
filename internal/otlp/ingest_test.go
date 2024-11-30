package otlp

import (
	"strings"
	"testing"
)

func TestDecodeTraceRequestStringAndNumericTimestamps(t *testing.T) {
	payload := `{
		"resourceSpans": [{
			"resource": {
				"attributes": [
					{"key": "service.name", "value": {"stringValue": "checkout-api"}},
					{"key": "deployment.environment", "value": {"stringValue": "production"}}
				]
			},
			"scopeSpans": [{
				"scope": {"name": "checkout-http", "version": "1.2.0"},
				"spans": [
					{
						"traceId": "4BF92F3577B34DA6A3CE929D0E0E4736",
						"spanId": "00F067AA0BA902B7",
						"parentSpanId": "",
						"name": "POST /v1/orders",
						"kind": 2,
						"startTimeUnixNano": "1704740000000000000",
						"endTimeUnixNano": 1704740000045000000,
						"attributes": [
							{"key": "http.route", "value": {"stringValue": "/v1/orders"}},
							{"key": "http.method", "value": {"stringValue": "POST"}},
							{"key": "http.status_code", "value": {"intValue": "201"}}
						],
						"status": {"code": 1}
					},
					{
						"traceId": "4bf92f3577b34da6a3ce929d0e0e4736",
						"spanId": "b7ad6b7169203331",
						"parentSpanId": "00f067aa0ba902b7",
						"name": "SELECT line_items",
						"kind": 3,
						"startTimeUnixNano": "1704740000010000000",
						"endTimeUnixNano": "1704740000022000000",
						"attributes": [
							{"key": "db.system", "value": {"stringValue": "postgresql"}},
							{"key": "db.statement", "value": {"stringValue": "SELECT * FROM line_items WHERE order_id = 4812"}}
						],
						"events": [
							{"timeUnixNano": "1704740000012000000", "name": "db.connection.acquired"}
						],
						"status": {"code": "STATUS_CODE_OK"}
					}
				]
			}]
		}]
	}`

	spans, err := DecodeTraceRequest(strings.NewReader(payload))
	if err != nil {
		t.Fatalf("unexpected decode error: %v", err)
	}
	if len(spans) != 2 {
		t.Fatalf("expected 2 spans, got %d", len(spans))
	}

	root := spans[0]
	if root.TraceID != "4bf92f3577b34da6a3ce929d0e0e4736" {
		t.Fatalf("expected lowercased traceId, got %q", root.TraceID)
	}
	if root.ServiceName != "checkout-api" {
		t.Fatalf("expected service checkout-api, got %q", root.ServiceName)
	}
	if root.Kind != "SERVER" || root.StatusCode != "OK" {
		t.Fatalf("unexpected kind/status: %s / %s", root.Kind, root.StatusCode)
	}
	if root.DurationNs != 45_000_000 {
		t.Fatalf("expected 45ms duration, got %d", root.DurationNs)
	}
	if root.HTTPStatusCode != 201 || root.HTTPRoute != "/v1/orders" {
		t.Fatalf("unexpected http metadata: %+v", root)
	}

	db := spans[1]
	if db.DBSystem != "postgresql" || db.DBStatement == "" {
		t.Fatalf("expected db metadata on child span, got %+v", db)
	}
	if len(db.Events) != 1 || db.Events[0].Name != "db.connection.acquired" {
		t.Fatalf("expected span event parsed, got %+v", db.Events)
	}
}

func TestDecodeTraceRequestValidationErrors(t *testing.T) {
	if _, err := DecodeTraceRequest(strings.NewReader("{bad json")); err == nil {
		t.Fatal("expected error for malformed json")
	}

	missingID := `{"resourceSpans":[{"scopeSpans":[{"spans":[{"traceId":"","spanId":"abc"}]}]}]}`
	if _, err := DecodeTraceRequest(strings.NewReader(missingID)); err != ErrMissingTraceID {
		t.Fatalf("expected ErrMissingTraceID, got %v", err)
	}
}

func TestDecodeLogsRequest(t *testing.T) {
	payload := `{
		"resourceLogs": [{
			"resource": {"attributes": [{"key": "service.name", "value": {"stringValue": "inventory-svc"}}]},
			"scopeLogs": [{
				"logRecords": [
					{
						"observedTimeUnixNano": "1704740000015000000",
						"severityNumber": 17,
						"body": {"stringValue": "stock lock contention on sku-882"},
						"traceId": "4bf92f3577b34da6a3ce929d0e0e4736",
						"spanId": "b7ad6b7169203331",
						"attributes": [{"key": "sku", "value": {"stringValue": "SKU-882"}}]
					},
					{
						"timeUnixNano": "1704740000016000000",
						"severityText": "warn",
						"body": {"stringValue": "uncorrelated health probe"}
					}
				]
			}]
		}]
	}`

	logs, err := DecodeLogsRequest(strings.NewReader(payload))
	if err != nil {
		t.Fatalf("unexpected log decode error: %v", err)
	}
	if len(logs) != 1 {
		t.Fatalf("expected 1 trace-correlated log, got %d", len(logs))
	}
	if logs[0].Severity != "ERROR" {
		t.Fatalf("expected ERROR severity from severityNumber 17, got %q", logs[0].Severity)
	}
	if logs[0].TimeUnixNano != 1704740000015000000 {
		t.Fatalf("expected fallback to observedTimeUnixNano, got %d", logs[0].TimeUnixNano)
	}
	if logs[0].Attributes["sku"] != "SKU-882" {
		t.Fatalf("expected log attribute sku, got %+v", logs[0].Attributes)
	}
}
