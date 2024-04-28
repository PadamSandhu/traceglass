package store

import (
	"fmt"
	"testing"

	"github.com/padamsandhu/traceglass/internal/otlp"
)

func TestRingStoreEvictionAndFilters(t *testing.T) {
	st := NewRingStore(3, 3, nil)
	base := uint64(1704740000_000_000_000)

	for i := 0; i < 4; i++ {
		tid := fmt.Sprintf("trace-%d", i)
		dur := uint64(10+i*20) * 1_000_000
		status := "OK"
		if i == 2 {
			status = "ERROR"
		}
		spans := []otlp.NormalizedSpan{
			{
				TraceID:           tid,
				SpanID:            "root-" + tid,
				ServiceName:       "checkout-api",
				Name:              "POST /v1/orders",
				Kind:              "SERVER",
				StartTimeUnixNano: base + uint64(i)*1_000_000_000,
				EndTimeUnixNano:   base + uint64(i)*1_000_000_000 + dur,
				DurationNs:        dur,
				StatusCode:        status,
			},
		}
		if i == 3 {
			for j := 0; j < 3; j++ {
				spans = append(spans, otlp.NormalizedSpan{
					TraceID:           tid,
					SpanID:            fmt.Sprintf("sql-%d", j),
					ParentSpanID:      "root-" + tid,
					ServiceName:       "checkout-api",
					Name:              "SELECT stock",
					Kind:              "CLIENT",
					StartTimeUnixNano: base + uint64(i)*1_000_000_000 + uint64(j*3)*1_000_000,
					EndTimeUnixNano:   base + uint64(i)*1_000_000_000 + uint64(j*3+2)*1_000_000,
					DurationNs:        2_000_000,
					DBStatement:       fmt.Sprintf("SELECT qty FROM inventory_stock WHERE sku_id = %d", 50+j),
				})
			}
		}
		if err := st.IngestSpans(spans); err != nil {
			t.Fatalf("ingest failed: %v", err)
		}
	}

	if _, ok := st.GetTrace("trace-0"); ok {
		t.Fatal("expected trace-0 to be evicted when capacity=3")
	}
	if st.Info().TraceCount != 3 {
		t.Fatalf("expected 3 traces in ring, got %d", st.Info().TraceCount)
	}

	errTrue := true
	errTraces := st.ListTraces(TraceFilter{HasError: &errTrue})
	if len(errTraces) != 1 || errTraces[0].TraceID != "trace-2" {
		t.Fatalf("expected only trace-2 with error, got %+v", errTraces)
	}

	nplusTrue := true
	nplusTraces := st.ListTraces(TraceFilter{HasNPlusOne: &nplusTrue})
	if len(nplusTraces) != 1 || nplusTraces[0].TraceID != "trace-3" {
		t.Fatalf("expected trace-3 with N+1, got %+v", nplusTraces)
	}

	slowMatched := st.ListTraces(TraceFilter{MinDurationMs: 65})
	if len(slowMatched) != 1 || slowMatched[0].TraceID != "trace-3" {
		t.Fatalf("expected minDurationMs=65 match for trace-3, got %+v", slowMatched)
	}
}

