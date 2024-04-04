package store

import (
	"strings"
	"sync"

	"github.com/padamsandhu/traceglass/internal/analyzer"
	"github.com/padamsandhu/traceglass/internal/otlp"
)

const DefaultRingCapacity = 500

type StoreInfo struct {
	TraceCount int `json:"traceCount"`
	SpanCount  int `json:"spanCount"`
	LogCount   int `json:"logCount"`
	Capacity   int `json:"capacity"`
}

type traceBucket struct {
	spansByID map[string]otlp.NormalizedSpan
	logs      []otlp.NormalizedLog
	cached    *analyzer.TraceAnalysis
}

type RingStore struct {
	mu              sync.RWMutex
	capacity        int
	nplus1Threshold int
	wal             *WAL
	order           []string
	buckets         map[string]*traceBucket
}

func NewRingStore(capacity int, nplus1Threshold int, wal *WAL) *RingStore {
	if capacity <= 0 {
		capacity = DefaultRingCapacity
	}
	if nplus1Threshold <= 0 {
		nplus1Threshold = analyzer.DefaultNPlusOneThreshold
	}
	return &RingStore{
		capacity:        capacity,
		nplus1Threshold: nplus1Threshold,
		wal:             wal,
		buckets:         make(map[string]*traceBucket),
	}
}

func (s *RingStore) IngestSpans(spans []otlp.NormalizedSpan) error {
	if len(spans) == 0 {
		return nil
	}
	s.mu.Lock()
	s.applySpansLocked(spans)
	s.mu.Unlock()
	if s.wal != nil {
		return s.wal.Append(spans, nil)
	}
	return nil
}

func (s *RingStore) applySpansLocked(spans []otlp.NormalizedSpan) {
	for _, sp := range spans {
		if sp.TraceID == "" || sp.SpanID == "" {
			continue
		}
		b := s.ensureBucketLocked(sp.TraceID)
		b.spansByID[sp.SpanID] = sp
		b.cached = nil
	}
}

func (s *RingStore) ensureBucketLocked(traceID string) *traceBucket {
	if b, ok := s.buckets[traceID]; ok {
		return b
	}
	for len(s.order) >= s.capacity {
		evictID := s.order[0]
		s.order = s.order[1:]
		delete(s.buckets, evictID)
	}
	b := &traceBucket{
		spansByID: make(map[string]otlp.NormalizedSpan),
	}
	s.order = append(s.order, traceID)
	s.buckets[traceID] = b
	return b
}

func (s *RingStore) GetTrace(traceID string) (*analyzer.TraceAnalysis, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, ok := s.buckets[strings.ToLower(strings.TrimSpace(traceID))]
	if !ok {
		return nil, false
	}
	if b.cached != nil {
		return b.cached, true
	}
	spans := make([]otlp.NormalizedSpan, 0, len(b.spansByID))
	for _, sp := range b.spansByID {
		spans = append(spans, sp)
	}
	b.cached = analyzer.AnalyzeTrace(traceID, spans, b.logs, s.nplus1Threshold)
	return b.cached, true
}
