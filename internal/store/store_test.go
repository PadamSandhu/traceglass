package store

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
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

	sqlMatched := st.ListTraces(TraceFilter{SQLFingerprint: "inventory_stock"})
	if len(sqlMatched) != 1 || sqlMatched[0].TraceID != "trace-3" {
		t.Fatalf("expected sqlFingerprint match for trace-3, got %+v", sqlMatched)
	}

	slowMatched := st.ListTraces(TraceFilter{MinDurationMs: 65})
	if len(slowMatched) != 1 || slowMatched[0].TraceID != "trace-3" {
		t.Fatalf("expected minDurationMs=65 match for trace-3, got %+v", slowMatched)
	}
}

func TestWALAppendReplayAndCorruptTail(t *testing.T) {
	dir := t.TempDir()
	walPath := filepath.Join(dir, "traceglass.wal")

	wal, err := OpenWAL(walPath)
	if err != nil {
		t.Fatalf("open wal: %v", err)
	}

	st := NewRingStore(50, 3, wal)
	base := uint64(1704740000_000_000_000)
	if err := st.IngestSpans([]otlp.NormalizedSpan{{
		TraceID:           "wal-trace-1",
		SpanID:            "sp-1",
		ServiceName:       "ledger-worker",
		Name:              "settle-batch",
		Kind:              "CONSUMER",
		StartTimeUnixNano: base,
		EndTimeUnixNano:   base + 15_000_000,
		DurationNs:        15_000_000,
		StatusCode:        "OK",
	}}); err != nil {
		t.Fatalf("ingest spans: %v", err)
	}
	if err := st.IngestLogs([]otlp.NormalizedLog{{
		TraceID:      "wal-trace-1",
		SpanID:       "sp-1",
		ServiceName:  "ledger-worker",
		TimeUnixNano: base + 5_000_000,
		Severity:     "INFO",
		Body:         "settled 14 postings",
	}}); err != nil {
		t.Fatalf("ingest logs: %v", err)
	}
	_ = wal.Close()

	f, err := os.OpenFile(walPath, os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		t.Fatalf("open wal for append: %v", err)
	}
	_, _ = f.WriteString("{\"spans\":[{\"traceId\":\"truncated")
	_ = f.Close()

	wal2, err := OpenWAL(walPath)
	if err != nil {
		t.Fatalf("reopen wal: %v", err)
	}
	defer wal2.Close()

	st2 := NewRingStore(50, 3, wal2)
	if err := st2.ReplayWAL(); err != nil {
		t.Fatalf("replay wal: %v", err)
	}

	tr, ok := st2.GetTrace("wal-trace-1")
	if !ok {
		t.Fatal("expected wal-trace-1 recovered after replay")
	}
	if len(tr.Spans) != 1 || len(tr.Logs) != 1 {
		t.Fatalf("expected 1 span and 1 log replayed, got %d spans, %d logs", len(tr.Spans), len(tr.Logs))
	}

	if err := st2.Clear(); err != nil {
		t.Fatalf("clear store: %v", err)
	}
	if st2.Info().TraceCount != 0 {
		t.Fatal("expected 0 traces after clear")
	}
}

func TestRingStoreConcurrentAccess(t *testing.T) {
	st := NewRingStore(20, 3, nil)
	base := uint64(1704740000_000_000_000)

	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			for i := 0; i < 15; i++ {
				tid := fmt.Sprintf("concurrent-%d-%d", worker, i)
				_ = st.IngestSpans([]otlp.NormalizedSpan{{
					TraceID:           tid,
					SpanID:            "sp-" + tid,
					ServiceName:       "shipping-quoter",
					Name:              "quote-rate",
					Kind:              "SERVER",
					StartTimeUnixNano: base,
					EndTimeUnixNano:   base + 5_000_000,
					DurationNs:        5_000_000,
				}})
				_ = st.ListTraces(TraceFilter{Limit: 10})
				_ = st.ServiceStats()
			}
		}(g)
	}
	wg.Wait()

	if info := st.Info(); info.TraceCount != 20 {
		t.Fatalf("expected ring capped at 20, got %d", info.TraceCount)
	}
}
