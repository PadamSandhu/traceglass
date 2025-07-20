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

type interval struct {
	start uint64
	end   uint64
}

func AnalyzeTrace(traceID string, rawSpans []otlp.NormalizedSpan, rawLogs []otlp.NormalizedLog, nplus1Threshold int) *TraceAnalysis {
	analysis := &TraceAnalysis{
		TraceID:          traceID,
		NPlusOneWarnings: []NPlusOneWarning{},
		Spans:            []WaterfallSpan{},
		Logs:             []otlp.NormalizedLog{},
	}

	if len(rawSpans) == 0 && len(rawLogs) == 0 {
		return analysis
	}

	logs := make([]otlp.NormalizedLog, len(rawLogs))
	copy(logs, rawLogs)
	sort.Slice(logs, func(i, j int) bool {
		if logs[i].TimeUnixNano != logs[j].TimeUnixNano {
			return logs[i].TimeUnixNano < logs[j].TimeUnixNano
		}
		return logs[i].Body < logs[j].Body
	})
	analysis.Logs = logs

	if len(rawSpans) == 0 {
		analysis.RootService = logs[0].ServiceName
		analysis.RootSpanName = "log-only-trace"
		analysis.StartTimeUnixNano = logs[0].TimeUnixNano
		analysis.EndTimeUnixNano = logs[len(logs)-1].TimeUnixNano
		if analysis.EndTimeUnixNano >= analysis.StartTimeUnixNano {
			analysis.DurationNs = analysis.EndTimeUnixNano - analysis.StartTimeUnixNano
		}
		return analysis
	}

	spans := make([]otlp.NormalizedSpan, len(rawSpans))
	copy(spans, rawSpans)
	sort.Slice(spans, func(i, j int) bool {
		if spans[i].StartTimeUnixNano != spans[j].StartTimeUnixNano {
			return spans[i].StartTimeUnixNano < spans[j].StartTimeUnixNano
		}
		if spans[i].EndTimeUnixNano != spans[j].EndTimeUnixNano {
			return spans[i].EndTimeUnixNano > spans[j].EndTimeUnixNano
		}
		return spans[i].SpanID < spans[j].SpanID
	})

	byID := make(map[string]otlp.NormalizedSpan, len(spans))
	for _, sp := range spans {
		byID[sp.SpanID] = sp
	}

	childrenMap := make(map[string][]otlp.NormalizedSpan)
	var roots []otlp.NormalizedSpan
	orphanIDs := make(map[string]bool)

	for _, sp := range spans {
		if sp.ParentSpanID == "" {
			roots = append(roots, sp)
			continue
		}
		if _, exists := byID[sp.ParentSpanID]; exists && sp.ParentSpanID != sp.SpanID {
			childrenMap[sp.ParentSpanID] = append(childrenMap[sp.ParentSpanID], sp)
		} else {
			orphanIDs[sp.SpanID] = true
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
	nplusOneSpanIDs := make(map[string]bool)
	for _, w := range warnings {
		for _, id := range w.SpanIDs {
			nplusOneSpanIDs[id] = true
		}
	}

	criticalIDs := computeCriticalPath(roots, childrenMap)

	ordered := make([]WaterfallSpan, 0, len(spans))
	visited := make(map[string]bool, len(spans))

	var walk func(sp otlp.NormalizedSpan, depth int)
	walk = func(sp otlp.NormalizedSpan, depth int) {
		if visited[sp.SpanID] {
			return
		}
		visited[sp.SpanID] = true

		childList := childrenMap[sp.SpanID]
		childTime := mergedChildDuration(sp, childList)
		selfTime := uint64(0)
		if sp.DurationNs >= childTime {
			selfTime = sp.DurationNs - childTime
		}

		skewDetected := false
		var skewOffset int64
		if sp.ParentSpanID != "" {
			if parent, ok := byID[sp.ParentSpanID]; ok && sp.StartTimeUnixNano < parent.StartTimeUnixNano {
				skewDetected = true
				skewOffset = int64(sp.StartTimeUnixNano) - int64(parent.StartTimeUnixNano)
				analysis.HasClockSkew = true
			}
		}

		var fpHash, normSQL string
		if strings.TrimSpace(sp.DBStatement) != "" {
			normSQL = NormalizeSQL(sp.DBStatement)
			fpHash = FingerprintSQL(normSQL)
		}

		var offset uint64
		if sp.StartTimeUnixNano >= minStart {
			offset = sp.StartTimeUnixNano - minStart
		}

		isOrphan := orphanIDs[sp.SpanID]
		if isOrphan {
			analysis.OrphanCount++
		}

		ordered = append(ordered, WaterfallSpan{
			NormalizedSpan:    sp,
			Depth:             depth,
			OffsetNs:          offset,
			SelfTimeNs:        selfTime,
			ChildTimeNs:       childTime,
			IsCriticalPath:    criticalIDs[sp.SpanID],
			IsOrphan:          isOrphan,
			ClockSkewDetected: skewDetected,
			SkewOffsetNs:      skewOffset,
			SQLFingerprint:    fpHash,
			NormalizedSQL:     normSQL,
			IsNPlusOne:        nplusOneSpanIDs[sp.SpanID],
		})

		for _, child := range childList {
			walk(child, depth+1)
		}
	}

	for _, r := range roots {
		walk(r, 0)
	}
	for _, sp := range spans {
		if !visited[sp.SpanID] {
			walk(sp, 0)
		}
	}

	primaryRoot := roots[0]
	for _, r := range roots {
		if !orphanIDs[r.SpanID] {
			primaryRoot = r
			break
		}
	}

	analysis.RootService = primaryRoot.ServiceName
	analysis.RootSpanName = primaryRoot.Name
	analysis.StartTimeUnixNano = minStart
	analysis.EndTimeUnixNano = maxEnd
	if maxEnd >= minStart {
		analysis.DurationNs = maxEnd - minStart
	}
	analysis.SpanCount = len(ordered)
	analysis.ErrorCount = errorCount
	analysis.HasError = errorCount > 0
	analysis.HasNPlusOne = len(warnings) > 0
	if warnings != nil {
		analysis.NPlusOneWarnings = warnings
	}
	analysis.Spans = ordered

	return analysis
}

func mergedChildDuration(parent otlp.NormalizedSpan, children []otlp.NormalizedSpan) uint64 {
	if len(children) == 0 || parent.EndTimeUnixNano <= parent.StartTimeUnixNano {
		return 0
	}
	var ivs []interval
	for _, c := range children {
		s := c.StartTimeUnixNano
		e := c.EndTimeUnixNano
		if e <= s {
			continue
		}
		if s < parent.StartTimeUnixNano {
			s = parent.StartTimeUnixNano
		}
		if e > parent.EndTimeUnixNano {
			e = parent.EndTimeUnixNano
		}
		if e > s {
			ivs = append(ivs, interval{start: s, end: e})
		}
	}
	if len(ivs) == 0 {
		return 0
	}
	sort.Slice(ivs, func(i, j int) bool {
		if ivs[i].start != ivs[j].start {
			return ivs[i].start < ivs[j].start
		}
		return ivs[i].end < ivs[j].end
	})
	var total uint64
	curStart, curEnd := ivs[0].start, ivs[0].end
	for i := 1; i < len(ivs); i++ {
		if ivs[i].start <= curEnd {
			if ivs[i].end > curEnd {
				curEnd = ivs[i].end
			}
		} else {
			total += curEnd - curStart
			curStart, curEnd = ivs[i].start, ivs[i].end
		}
	}
	total += curEnd - curStart
	return total
}

func computeCriticalPath(roots []otlp.NormalizedSpan, childrenMap map[string][]otlp.NormalizedSpan) map[string]bool {
	critical := make(map[string]bool)
	if len(roots) == 0 {
		return critical
	}

	targetRoot := roots[0]
	for _, r := range roots[1:] {
		if r.EndTimeUnixNano > targetRoot.EndTimeUnixNano {
			targetRoot = r
		}
	}

	var markWindow func(sp otlp.NormalizedSpan, winStart uint64, winEnd uint64)
	markWindow = func(sp otlp.NormalizedSpan, winStart uint64, winEnd uint64) {
		critical[sp.SpanID] = true
		if winEnd <= winStart {
			return
		}
		children := childrenMap[sp.SpanID]
		if len(children) == 0 {
			return
		}

		cursorEnd := winEnd
		for cursorEnd > winStart {
			bestIdx := -1
			var bestEnd uint64
			for idx, c := range children {
				if c.EndTimeUnixNano <= winStart || c.StartTimeUnixNano >= cursorEnd {
					continue
				}
				effectiveEnd := c.EndTimeUnixNano
				if effectiveEnd > cursorEnd {
					effectiveEnd = cursorEnd
				}
				if bestIdx == -1 || effectiveEnd > bestEnd || (effectiveEnd == bestEnd && c.DurationNs > children[bestIdx].DurationNs) {
					bestIdx = idx
					bestEnd = effectiveEnd
				}
			}
			if bestIdx == -1 {
				break
			}
			chosen := children[bestIdx]
			subStart := chosen.StartTimeUnixNano
			if subStart < winStart {
				subStart = winStart
			}
			markWindow(chosen, subStart, bestEnd)
			if subStart <= winStart {
				break
			}
			cursorEnd = subStart
		}
	}

	markWindow(targetRoot, targetRoot.StartTimeUnixNano, targetRoot.EndTimeUnixNano)
	return critical
}
