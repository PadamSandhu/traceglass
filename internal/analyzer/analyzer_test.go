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

