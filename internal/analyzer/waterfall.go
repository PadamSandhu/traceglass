package analyzer

import (
	"sort"
	"strings"

	"github.com/padamsandhu/traceglass/internal/otlp"
)

type WaterfallSpan struct {
	otlp.NormalizedSpan
	Depth             int    `json:"depth"`
	OffsetNs          uint64 `json:"offsetNs"`
	SelfTimeNs        uint64 `json:"selfTimeNs"`
	ChildTimeNs       uint64 `json:"childTimeNs"`
	IsCriticalPath    bool   `json:"isCriticalPath"`
	IsOrphan          bool   `json:"isOrphan"`
	ClockSkewDetected bool   `json:"clockSkewDetected"`
	SkewOffsetNs      int64  `json:"skewOffsetNs,omitempty"`
	SQLFingerprint    string `json:"sqlFingerprint,omitempty"`
	NormalizedSQL     string `json:"normalizedSql,omitempty"`
	IsNPlusOne        bool   `json:"isNPlusOne,omitempty"`
}

type TraceAnalysis struct {
	TraceID           string               `json:"traceId"`
	RootService       string               `json:"rootService"`
	RootSpanName      string               `json:"rootSpanName"`
	StartTimeUnixNano uint64               `json:"startTimeUnixNano"`
	EndTimeUnixNano   uint64               `json:"endTimeUnixNano"`
	DurationNs        uint64               `json:"durationNs"`
	SpanCount         int                  `json:"spanCount"`
	ErrorCount        int                  `json:"errorCount"`
	HasError          bool                 `json:"hasError"`
	HasClockSkew      bool                 `json:"hasClockSkew"`
	OrphanCount       int                  `json:"orphanCount"`
	HasNPlusOne       bool                 `json:"hasNPlusOne"`
	NPlusOneWarnings  []NPlusOneWarning    `json:"nPlusOneWarnings"`
	Spans             []WaterfallSpan      `json:"spans"`
	Logs              []otlp.NormalizedLog `json:"logs"`
}

func AnalyzeTrace(traceID string, rawSpans []otlp.NormalizedSpan, rawLogs []otlp.NormalizedLog, nplus1Threshold int) *TraceAnalysis {
	analysis := &TraceAnalysis{
		TraceID:          traceID,
		NPlusOneWarnings: []NPlusOneWarning{},
		Spans:            []WaterfallSpan{},
		Logs:             []otlp.NormalizedLog{},
	}
	if len(rawSpans) == 0 {
		return analysis
	}

	spans := make([]otlp.NormalizedSpan, len(rawSpans))
	copy(spans, rawSpans)
	sort.Slice(spans, func(i, j int) bool {
		if spans[i].StartTimeUnixNano != spans[j].StartTimeUnixNano {
			return spans[i].StartTimeUnixNano < spans[j].StartTimeUnixNano
		}
		return spans[i].SpanID < spans[j].SpanID
	})

	byID := make(map[string]otlp.NormalizedSpan, len(spans))
	for _, sp := range spans {
		byID[sp.SpanID] = sp
	}

	childrenMap := make(map[string][]otlp.NormalizedSpan)
	var roots []otlp.NormalizedSpan
	for _, sp := range spans {
		if sp.ParentSpanID == "" {
			roots = append(roots, sp)
			continue
		}
		if _, ok := byID[sp.ParentSpanID]; ok {
			childrenMap[sp.ParentSpanID] = append(childrenMap[sp.ParentSpanID], sp)
		} else {
			roots = append(roots, sp)
		}
	}

	minStart := spans[0].StartTimeUnixNano
	maxEnd := spans[0].EndTimeUnixNano
	errorCount := 0
	for _, sp := range spans {
		if sp.StartTimeUnixNano < minStart {
			minStart = sp.StartTimeUnixNano
		}
		if sp.EndTimeUnixNano > maxEnd {
			maxEnd = sp.EndTimeUnixNano
		}
		if sp.StatusCode == "ERROR" {
			errorCount++
		}
	}

	warnings := DetectNPlusOne(spans, nplus1Threshold, DefaultNPlusOneMaxGapNs)
	nplusOneIDs := make(map[string]bool)
	for _, w := range warnings {
		for _, id := range w.SpanIDs {
			nplusOneIDs[id] = true
		}
	}

	ordered := make([]WaterfallSpan, 0, len(spans))
	var walk func(sp otlp.NormalizedSpan, depth int)
	walk = func(sp otlp.NormalizedSpan, depth int) {
		var fpHash, normSQL string
		if strings.TrimSpace(sp.DBStatement) != "" {
			normSQL = NormalizeSQL(sp.DBStatement)
			fpHash = FingerprintSQL(normSQL)
		}
		ordered = append(ordered, WaterfallSpan{
			NormalizedSpan: sp,
			Depth:          depth,
			OffsetNs:       sp.StartTimeUnixNano - minStart,
			SelfTimeNs:     sp.DurationNs,
			SQLFingerprint: fpHash,
			NormalizedSQL:  normSQL,
			IsNPlusOne:     nplusOneIDs[sp.SpanID],
		})
		for _, child := range childrenMap[sp.SpanID] {
			walk(child, depth+1)
		}
	}
	for _, r := range roots {
		walk(r, 0)
	}

	analysis.RootService = roots[0].ServiceName
	analysis.RootSpanName = roots[0].Name
	analysis.StartTimeUnixNano = minStart
	analysis.EndTimeUnixNano = maxEnd
	analysis.DurationNs = maxEnd - minStart
	analysis.SpanCount = len(ordered)
	analysis.ErrorCount = errorCount
	analysis.HasError = errorCount > 0
	analysis.HasNPlusOne = len(warnings) > 0
	analysis.NPlusOneWarnings = warnings
	analysis.Spans = ordered
	return analysis
}
