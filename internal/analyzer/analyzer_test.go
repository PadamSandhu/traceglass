package analyzer

import (
	"fmt"
	"testing"

	"github.com/padamsandhu/traceglass/internal/otlp"
)

func TestNormalizeSQLAndFingerprints(t *testing.T) {
	q1 := "select id, sku from inventory_stock where warehouse_id = 42 and status = 'active' -- lookup"
	q2 := "SELECT id, sku FROM inventory_stock WHERE warehouse_id = 991 AND status = 'reserved' /* batch */"
	n1 := NormalizeSQL(q1)
	n2 := NormalizeSQL(q2)
	if n1 != n2 {
		t.Fatalf("expected identical normalized SQL:\n  %s\n  %s", n1, n2)
	}
	if n1 != "SELECT id, sku FROM inventory_stock WHERE warehouse_id = ? AND status = ?" {
		t.Fatalf("unexpected normalized SQL: %s", n1)
	}
	if FingerprintSQL(n1) != FingerprintSQL(n2) {
		t.Fatal("expected identical fingerprints")
	}

	inQ1 := "SELECT * FROM line_items WHERE order_id IN (101, 102, 103) AND sku = $1"
	inQ2 := "SELECT * FROM line_items WHERE order_id IN (999) AND sku = 'SKU-44'"
	if NormalizeSQL(inQ1) != NormalizeSQL(inQ2) {
		t.Fatalf("expected IN list collapse to match:\n  %s\n  %s", NormalizeSQL(inQ1), NormalizeSQL(inQ2))
	}

	escaped := "SELECT * FROM customers WHERE note = 'O''Reilly' AND tier = 2"
	if got := NormalizeSQL(escaped); got != "SELECT * FROM customers WHERE note = ? AND tier = ?" {
		t.Fatalf("escaped quote normalization failed: %s", got)
	}
}

func TestDetectNPlusOneBurstsVsNormalQueries(t *testing.T) {
	base := uint64(1704740000_000_000_000)
	spans := []otlp.NormalizedSpan{
		{
			TraceID:           "t1",
			SpanID:            "root",
			ServiceName:       "checkout-api",
			Name:              "POST /v1/orders",
			Kind:              "SERVER",
			StartTimeUnixNano: base,
			EndTimeUnixNano:   base + 80_000_000,
			DurationNs:        80_000_000,
		},
	}

	for i := 0; i < 4; i++ {
		st := base + uint64(5+i*6)*1_000_000
		spans = append(spans, otlp.NormalizedSpan{
			TraceID:           "t1",
			SpanID:            fmt.Sprintf("db-%d", i),
			ParentSpanID:      "root",
			ServiceName:       "checkout-api",
			Name:              "SELECT line_items",
			Kind:              "CLIENT",
			StartTimeUnixNano: st,
			EndTimeUnixNano:   st + 4_000_000,
			DurationNs:        4_000_000,
			DBSystem:          "postgresql",
			DBStatement:       fmt.Sprintf("SELECT * FROM line_items WHERE item_id = %d", 100+i),
		})
	}

	spans = append(spans, otlp.NormalizedSpan{
		TraceID:           "t1",
		SpanID:            "db-other-1",
		ParentSpanID:      "root",
		ServiceName:       "checkout-api",
		Name:              "SELECT orders",
		Kind:              "CLIENT",
		StartTimeUnixNano: base + 1_000_000,
		EndTimeUnixNano:   base + 3_000_000,
		DurationNs:        2_000_000,
		DBStatement:       "SELECT * FROM orders WHERE id = 500",
	})

	warnings := DetectNPlusOne(spans, 3, DefaultNPlusOneMaxGapNs)
	if len(warnings) != 1 {
		t.Fatalf("expected 1 N+1 warning, got %d (%+v)", len(warnings), warnings)
	}
	if warnings[0].Count != 4 || warnings[0].ParentSpanID != "root" {
		t.Fatalf("unexpected warning details: %+v", warnings[0])
	}
	if warnings[0].TotalDurationNs != 16_000_000 {
		t.Fatalf("expected 16ms total db duration, got %d", warnings[0].TotalDurationNs)
	}
}

func TestAnalyzeTraceWaterfallCriticalPathSkewAndOrphans(t *testing.T) {
	base := uint64(1704740000_000_000_000)
	spans := []otlp.NormalizedSpan{
		{
			TraceID:           "trace-1",
			SpanID:            "root",
			ServiceName:       "checkout-api",
			Name:              "POST /v1/orders",
			Kind:              "SERVER",
			HTTPRoute:         "/v1/orders",
			StartTimeUnixNano: base + 10_000_000,
			EndTimeUnixNano:   base + 110_000_000,
			DurationNs:        100_000_000,
			StatusCode:        "OK",
		},
		{
			TraceID:           "trace-1",
			SpanID:            "auth",
			ParentSpanID:      "root",
			ServiceName:       "checkout-api",
			Name:              "verify-session",
			Kind:              "INTERNAL",
			StartTimeUnixNano: base + 12_000_000,
			EndTimeUnixNano:   base + 32_000_000,
			DurationNs:        20_000_000,
			StatusCode:        "OK",
		},
		{
			TraceID:           "trace-1",
			SpanID:            "fraud",
			ParentSpanID:      "root",
			ServiceName:       "fraud-scorer",
			Name:              "score-risk",
			Kind:              "CLIENT",
			StartTimeUnixNano: base + 20_000_000,
			EndTimeUnixNano:   base + 40_000_000,
			DurationNs:        20_000_000,
			StatusCode:        "OK",
		},
		{
			TraceID:           "trace-1",
			SpanID:            "inventory",
			ParentSpanID:      "root",
			ServiceName:       "inventory-svc",
			Name:              "POST /v1/inventory/reserve",
			Kind:              "SERVER",
			HTTPRoute:         "/v1/inventory/reserve",
			StartTimeUnixNano: base + 40_000_000,
			EndTimeUnixNano:   base + 105_000_000,
			DurationNs:        65_000_000,
			StatusCode:        "ERROR",
		},
		{
			TraceID:           "trace-1",
			SpanID:            "skewed-child",
			ParentSpanID:      "inventory",
			ServiceName:       "inventory-svc",
			Name:              "cache-lookup",
			Kind:              "CLIENT",
			StartTimeUnixNano: base + 35_000_000,
			EndTimeUnixNano:   base + 50_000_000,
			DurationNs:        15_000_000,
			StatusCode:        "OK",
		},
		{
			TraceID:           "trace-1",
			SpanID:            "orphan-span",
			ParentSpanID:      "missing-parent",
			ServiceName:       "ledger-worker",
			Name:              "publish-event",
			Kind:              "PRODUCER",
			StartTimeUnixNano: base + 90_000_000,
			EndTimeUnixNano:   base + 98_000_000,
			DurationNs:        8_000_000,
			StatusCode:        "OK",
		},
	}

	analysis := AnalyzeTrace("trace-1", spans, nil, 3)
	if analysis.SpanCount != 6 {
		t.Fatalf("expected 6 spans, got %d", analysis.SpanCount)
	}
	if !analysis.HasError || analysis.ErrorCount != 1 {
		t.Fatalf("expected 1 error, got %d", analysis.ErrorCount)
	}
	if !analysis.HasClockSkew {
		t.Fatal("expected clock skew detected")
	}
	if analysis.OrphanCount != 1 {
		t.Fatalf("expected 1 orphan span, got %d", analysis.OrphanCount)
	}

	byID := make(map[string]WaterfallSpan)
	for _, s := range analysis.Spans {
		byID[s.SpanID] = s
	}

	// auth [12..32] + fraud [20..40] merge to [12..40] = 28ms, inventory [40..105] = 65ms -> childTime = 93ms, self = 7ms
	if byID["root"].ChildTimeNs != 93_000_000 || byID["root"].SelfTimeNs != 7_000_000 {
		t.Fatalf("unexpected root self/child split: child=%d self=%d", byID["root"].ChildTimeNs, byID["root"].SelfTimeNs)
	}
	if !byID["root"].IsCriticalPath || !byID["inventory"].IsCriticalPath {
		t.Fatalf("expected root and inventory on critical path: root=%v inv=%v", byID["root"].IsCriticalPath, byID["inventory"].IsCriticalPath)
	}
	if !byID["skewed-child"].ClockSkewDetected || byID["skewed-child"].SkewOffsetNs != -5_000_000 {
		t.Fatalf("expected skewed-child flagged with -5ms skew, got %+v", byID["skewed-child"])
	}
	if !byID["orphan-span"].IsOrphan {
		t.Fatal("expected orphan-span flagged as orphan")
	}
}

func TestComputeServiceStatsPercentiles(t *testing.T) {
	base := uint64(1704740000_000_000_000)
	durationsMs := []uint64{10, 20, 30, 40, 100}
	var analyses []*TraceAnalysis
	for i, d := range durationsMs {
		sp := otlp.NormalizedSpan{
			TraceID:           fmt.Sprintf("tr-%d", i),
			SpanID:            fmt.Sprintf("sp-%d", i),
			ServiceName:       "catalog-search",
			Name:              "GET /v1/catalog/items",
			Kind:              "SERVER",
			HTTPRoute:         "/v1/catalog/items",
			StartTimeUnixNano: base,
			EndTimeUnixNano:   base + d*1_000_000,
			DurationNs:        d * 1_000_000,
			StatusCode:        "OK",
		}
		if i == 4 {
			sp.StatusCode = "ERROR"
		}
		analyses = append(analyses, AnalyzeTrace(sp.TraceID, []otlp.NormalizedSpan{sp}, nil, 3))
	}

	stats := ComputeServiceStats(analyses)
	if len(stats) != 1 {
		t.Fatalf("expected 1 service-route bucket, got %d", len(stats))
	}
	s := stats[0]
	if s.RequestCount != 5 || s.ErrorCount != 1 || s.ErrorRate != 0.2 {
		t.Fatalf("unexpected counts/errors: %+v", s)
	}
	if s.P50Ms != 30 || s.AvgMs != 40 || s.MaxMs != 100 {
		t.Fatalf("unexpected percentiles: %+v", s)
	}
	if s.P95Ms <= 80 || s.P99Ms <= 95 {
		t.Fatalf("expected high tail percentiles, got p95=%.2f p99=%.2f", s.P95Ms, s.P99Ms)
	}
}
