package analyzer

import (
	"math"
	"sort"
)

type ServiceRouteStats struct {
	ServiceName   string  `json:"serviceName"`
	Route         string  `json:"route"`
	RequestCount  int     `json:"requestCount"`
	ErrorCount    int     `json:"errorCount"`
	ErrorRate     float64 `json:"errorRate"`
	NPlusOneCount int     `json:"nPlusOneCount"`
	P50Ms         float64 `json:"p50Ms"`
	P95Ms         float64 `json:"p95Ms"`
	P99Ms         float64 `json:"p99Ms"`
	AvgMs         float64 `json:"avgMs"`
	MaxMs         float64 `json:"maxMs"`
}

func ComputeServiceStats(analyses []*TraceAnalysis) []ServiceRouteStats {
	type statKey struct {
		service string
		route   string
	}
	type bucket struct {
		durationsMs   []float64
		errors        int
		nPlusOneCount int
	}

	buckets := make(map[statKey]*bucket)

	for _, tr := range analyses {
		if tr == nil || len(tr.Spans) == 0 {
			continue
		}

		warningCountsByService := make(map[string]int)
		for _, w := range tr.NPlusOneWarnings {
			warningCountsByService[w.ServiceName]++
		}

		recorded := make(map[statKey]bool)
		seenService := make(map[string]bool)

		for _, sp := range tr.Spans {
			if sp.Kind != "SERVER" && sp.Kind != "CONSUMER" && sp.Depth != 0 {
				continue
			}
			route := sp.HTTPRoute
			if route == "" {
				route = sp.Name
			}
			k := statKey{service: sp.ServiceName, route: route}
			b, ok := buckets[k]
			if !ok {
				b = &bucket{}
				buckets[k] = b
			}
			b.durationsMs = append(b.durationsMs, float64(sp.DurationNs)/1e6)
			if sp.StatusCode == "ERROR" {
				b.errors++
			}
			if !recorded[k] && !seenService[sp.ServiceName] {
				b.nPlusOneCount += warningCountsByService[sp.ServiceName]
				seenService[sp.ServiceName] = true
			}
			recorded[k] = true
		}

		for _, sp := range tr.Spans {
			if seenService[sp.ServiceName] {
				continue
			}
			route := sp.HTTPRoute
			if route == "" {
				route = sp.Name
			}
			k := statKey{service: sp.ServiceName, route: route}
			b, ok := buckets[k]
			if !ok {
				b = &bucket{}
				buckets[k] = b
			}
			b.durationsMs = append(b.durationsMs, float64(sp.DurationNs)/1e6)
			if sp.StatusCode == "ERROR" {
				b.errors++
			}
			b.nPlusOneCount += warningCountsByService[sp.ServiceName]
			seenService[sp.ServiceName] = true
		}
	}

	out := make([]ServiceRouteStats, 0, len(buckets))
	for k, b := range buckets {
		sort.Float64s(b.durationsMs)
		n := len(b.durationsMs)
		sum := 0.0
		for _, d := range b.durationsMs {
			sum += d
		}
		errRate := 0.0
		if n > 0 {
			errRate = round2(float64(b.errors) / float64(n))
		}
		out = append(out, ServiceRouteStats{
			ServiceName:   k.service,
			Route:         k.route,
			RequestCount:  n,
			ErrorCount:    b.errors,
			ErrorRate:     errRate,
			NPlusOneCount: b.nPlusOneCount,
			P50Ms:         round2(percentile(b.durationsMs, 0.50)),
			P95Ms:         round2(percentile(b.durationsMs, 0.95)),
			P99Ms:         round2(percentile(b.durationsMs, 0.99)),
			AvgMs:         round2(sum / float64(n)),
			MaxMs:         round2(b.durationsMs[n-1]),
		})
	}

	sort.Slice(out, func(i, j int) bool {
		if out[i].ServiceName != out[j].ServiceName {
			return out[i].ServiceName < out[j].ServiceName
		}
		if out[i].RequestCount != out[j].RequestCount {
			return out[i].RequestCount > out[j].RequestCount
		}
		return out[i].Route < out[j].Route
	})

	return out
}

func percentile(sorted []float64, p float64) float64 {
	n := len(sorted)
	if n == 0 {
		return 0
	}
	if n == 1 {
		return sorted[0]
	}
	pos := p * float64(n-1)
	lo := int(math.Floor(pos))
	hi := int(math.Ceil(pos))
	if lo == hi {
		return sorted[lo]
	}
	frac := pos - float64(lo)
	return sorted[lo]*(1-frac) + sorted[hi]*frac
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}
