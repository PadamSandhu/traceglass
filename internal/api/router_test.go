package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/padamsandhu/traceglass/internal/analyzer"
	"github.com/padamsandhu/traceglass/internal/store"
)

func TestRouterEndToEndOTLPAndSearchAPI(t *testing.T) {
	st := store.NewRingStore(100, 3, nil)
	srv := httptest.NewServer(NewRouter(st, ""))
	defer srv.Close()

	tracePayload := `{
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
					},
					{
						"traceId": "aa11bb22cc33dd44ee55ff6677889900",
						"spanId": "2222333344445552",
						"parentSpanId": "1111222233334444",
						"name": "SELECT line_items",
						"kind": 3,
						"startTimeUnixNano": "1704740000016000000",
						"endTimeUnixNano": "1704740000021000000",
						"attributes": [{"key": "db.statement", "value": {"stringValue": "SELECT * FROM line_items WHERE sku_id = 11"}}],
						"status": {"code": 1}
					},
					{
						"traceId": "aa11bb22cc33dd44ee55ff6677889900",
						"spanId": "2222333344445553",
						"parentSpanId": "1111222233334444",
						"name": "SELECT line_items",
						"kind": 3,
						"startTimeUnixNano": "1704740000022000000",
						"endTimeUnixNano": "1704740000027000000",
						"attributes": [{"key": "db.statement", "value": {"stringValue": "SELECT * FROM line_items WHERE sku_id = 12"}}],
						"status": {"code": 1}
					}
				]
			}]
		}]
	}`

	resp, err := http.Post(srv.URL+"/v1/traces", "application/json", bytes.NewBufferString(tracePayload))
	if err != nil {
		t.Fatalf("post traces: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on POST /v1/traces, got %d", resp.StatusCode)
	}

	logPayload := `{
		"resourceLogs": [{
			"resource": {"attributes": [{"key": "service.name", "value": {"stringValue": "checkout-api"}}]},
			"scopeLogs": [{
				"logRecords": [{
					"timeUnixNano": "1704740000055000000",
					"severityText": "ERROR",
					"body": {"stringValue": "order checkout timed out waiting on reserve"},
					"traceId": "aa11bb22cc33dd44ee55ff6677889900",
					"spanId": "1111222233334444"
				}]
			}]
		}]
	}`
	logResp, err := http.Post(srv.URL+"/v1/logs", "application/json", bytes.NewBufferString(logPayload))
	if err != nil {
		t.Fatalf("post logs: %v", err)
	}
	logResp.Body.Close()
	if logResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on POST /v1/logs, got %d", logResp.StatusCode)
	}

	healthResp, err := http.Get(srv.URL + "/api/health")
	if err != nil {
		t.Fatalf("get health: %v", err)
	}
	var health map[string]any
	_ = json.NewDecoder(healthResp.Body).Decode(&health)
	healthResp.Body.Close()
	if health["status"] != "ok" || health["traceCount"].(float64) != 1 {
		t.Fatalf("unexpected health response: %+v", health)
	}

	listResp, err := http.Get(srv.URL + "/api/traces?service=checkout-api&hasError=true&hasNPlusOne=true&minDurationMs=50&sqlFingerprint=line_items")
	if err != nil {
		t.Fatalf("get traces: %v", err)
	}
	var listBody struct {
		Traces []store.TraceSummary `json:"traces"`
		Total  int                  `json:"total"`
	}
	_ = json.NewDecoder(listResp.Body).Decode(&listBody)
	listResp.Body.Close()
	if listBody.Total != 1 || len(listBody.Traces) != 1 {
		t.Fatalf("expected 1 filtered trace, got %+v", listBody)
	}

	detailResp, err := http.Get(srv.URL + "/api/traces/aa11bb22cc33dd44ee55ff6677889900")
	if err != nil {
		t.Fatalf("get trace detail: %v", err)
	}
	var detail analyzer.TraceAnalysis
	_ = json.NewDecoder(detailResp.Body).Decode(&detail)
	detailResp.Body.Close()
	if len(detail.Spans) != 4 || len(detail.NPlusOneWarnings) != 1 || len(detail.Logs) != 1 {
		t.Fatalf("unexpected trace detail: spans=%d n1=%d logs=%d", len(detail.Spans), len(detail.NPlusOneWarnings), len(detail.Logs))
	}

	notFoundResp, err := http.Get(srv.URL + "/api/traces/doesnotexist")
	if err != nil {
		t.Fatalf("get missing trace: %v", err)
	}
	notFoundResp.Body.Close()
	if notFoundResp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404 for missing trace, got %d", notFoundResp.StatusCode)
	}

	statsResp, err := http.Get(srv.URL + "/api/services/stats")
	if err != nil {
		t.Fatalf("get stats: %v", err)
	}
	var statsBody struct {
		Services []analyzer.ServiceRouteStats `json:"services"`
	}
	_ = json.NewDecoder(statsResp.Body).Decode(&statsBody)
	statsResp.Body.Close()
	if len(statsBody.Services) != 1 || statsBody.Services[0].NPlusOneCount != 1 {
		t.Fatalf("unexpected service stats: %+v", statsBody)
	}

	delReq, _ := http.NewRequest(http.MethodDelete, srv.URL+"/api/traces", nil)
	delResp, err := http.DefaultClient.Do(delReq)
	if err != nil {
		t.Fatalf("delete traces: %v", err)
	}
	delResp.Body.Close()
	if delResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on DELETE /api/traces, got %d", delResp.StatusCode)
	}
}

func TestRouterBadRequestsAndCORS(t *testing.T) {
	st := store.NewRingStore(50, 3, nil)
	srv := httptest.NewServer(NewRouter(st, ""))
	defer srv.Close()

	badTraceResp, err := http.Post(srv.URL+"/v1/traces", "application/json", bytes.NewBufferString("{bad"))
	if err != nil {
		t.Fatalf("post bad trace: %v", err)
	}
	badTraceResp.Body.Close()
	if badTraceResp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 on bad trace payload, got %d", badTraceResp.StatusCode)
	}

	badLogResp, err := http.Post(srv.URL+"/v1/logs", "application/json", bytes.NewBufferString("{bad"))
	if err != nil {
		t.Fatalf("post bad log: %v", err)
	}
	badLogResp.Body.Close()
	if badLogResp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 on bad log payload, got %d", badLogResp.StatusCode)
	}

	optReq, _ := http.NewRequest(http.MethodOptions, srv.URL+"/api/traces", nil)
	optResp, err := http.DefaultClient.Do(optReq)
	if err != nil {
		t.Fatalf("options request: %v", err)
	}
	optResp.Body.Close()
	if optResp.StatusCode != http.StatusNoContent {
		t.Fatalf("expected 204 on OPTIONS preflight, got %d", optResp.StatusCode)
	}
	if optResp.Header.Get("Access-Control-Allow-Origin") != "*" {
		t.Fatalf("expected CORS header, got %q", optResp.Header.Get("Access-Control-Allow-Origin"))
	}
}
