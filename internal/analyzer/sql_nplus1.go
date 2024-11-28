package analyzer

import (
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"sort"
	"strings"
	"unicode"

	"github.com/padamsandhu/traceglass/internal/otlp"
)

const (
	DefaultNPlusOneThreshold = 3
	DefaultNPlusOneMaxGapNs  = uint64(100_000_000)
)

type NPlusOneWarning struct {
	FingerprintHash string   `json:"fingerprintHash"`
	NormalizedSQL   string   `json:"normalizedSql"`
	SampleSQL       string   `json:"sampleSql"`
	ParentSpanID    string   `json:"parentSpanId"`
	ParentSpanName  string   `json:"parentSpanName"`
	ServiceName     string   `json:"serviceName"`
	Count           int      `json:"count"`
	TotalDurationNs uint64   `json:"totalDurationNs"`
	MaxGapNs        uint64   `json:"maxGapNs"`
	SpanIDs         []string `json:"spanIds"`
}

var sqlKeywords = map[string]bool{
	"SELECT": true, "FROM": true, "WHERE": true, "AND": true, "OR": true,
	"NOT": true, "IN": true, "IS": true, "NULL": true, "INSERT": true,
	"INTO": true, "VALUES": true, "UPDATE": true, "SET": true, "DELETE": true,
	"JOIN": true, "LEFT": true, "RIGHT": true, "INNER": true, "OUTER": true,
	"ON": true, "AS": true, "ORDER": true, "BY": true, "GROUP": true,
	"HAVING": true, "LIMIT": true, "OFFSET": true, "RETURNING": true,
	"DISTINCT": true, "COUNT": true, "SUM": true, "AVG": true, "MIN": true,
	"MAX": true, "ASC": true, "DESC": true, "LIKE": true, "BETWEEN": true,
	"EXISTS": true, "CASE": true, "WHEN": true, "THEN": true, "ELSE": true,
	"END": true, "FOR": true, "LOCK": true,
}

var inCollapseRe = regexp.MustCompile(`(?i)\bIN\s*\(\s*\?(?:\s*,\s*\?)*\s*\)`)

func NormalizeSQL(raw string) string {
	n := len(raw)
	if n == 0 {
		return ""
	}
	var tokens []string
	i := 0
	for i < n {
		ch := raw[i]
		if unicode.IsSpace(rune(ch)) {
			i++
			continue
		}
		if ch == '-' && i+1 < n && raw[i+1] == '-' {
			i += 2
			for i < n && raw[i] != '\n' {
				i++
			}
			continue
		}
		if ch == '/' && i+1 < n && raw[i+1] == '*' {
			i += 2
			for i+1 < n && !(raw[i] == '*' && raw[i+1] == '/') {
				i++
			}
			i += 2
			continue
		}
		if ch == '\'' {
			i++
			for i < n {
				if raw[i] == '\\' && i+1 < n {
					i += 2
					continue
				}
				if raw[i] == '\'' {
					if i+1 < n && raw[i+1] == '\'' {
						i += 2
						continue
					}
					i++
					break
				}
				i++
			}
			tokens = append(tokens, "?")
			continue
		}
		if ch == '"' || ch == '`' {
			quote := ch
			start := i
			i++
			for i < n && raw[i] != quote {
				i++
			}
			if i < n {
				i++
			}
			tokens = append(tokens, raw[start:i])
			continue
		}
		if ch == '$' && i+1 < n && isDigit(raw[i+1]) {
			i++
			for i < n && isDigit(raw[i]) {
				i++
			}
			tokens = append(tokens, "?")
			continue
		}
		if (ch == ':' || ch == '@') && i+1 < n && (isIdentStart(raw[i+1]) || isDigit(raw[i+1])) {
			i++
			for i < n && isIdentPart(raw[i]) {
				i++
			}
			tokens = append(tokens, "?")
			continue
		}
		if isDigit(ch) {
			if ch == '0' && i+1 < n && (raw[i+1] == 'x' || raw[i+1] == 'X') {
				i += 2
				for i < n && isHexDigit(raw[i]) {
					i++
				}
			} else {
				for i < n && (isDigit(raw[i]) || raw[i] == '.') {
					i++
				}
			}
			tokens = append(tokens, "?")
			continue
		}
		if isIdentStart(ch) {
			start := i
			i++
			for i < n && isIdentPart(raw[i]) {
				i++
			}
			word := raw[start:i]
			upper := strings.ToUpper(word)
			if sqlKeywords[upper] {
				tokens = append(tokens, upper)
			} else {
				tokens = append(tokens, word)
			}
			continue
		}
		if ch == '?' {
			tokens = append(tokens, "?")
			i++
			continue
		}
		if i+1 < n {
			pair := raw[i : i+2]
			if pair == "<=" || pair == ">=" || pair == "<>" || pair == "!=" {
				tokens = append(tokens, pair)
				i += 2
				continue
			}
		}
		tokens = append(tokens, string(ch))
		i++
	}

	joined := formatSQLTokens(tokens)
	return inCollapseRe.ReplaceAllString(joined, "IN (?)")
}

func formatSQLTokens(tokens []string) string {
	if len(tokens) == 0 {
		return ""
	}
	var b strings.Builder
	for idx, tok := range tokens {
		if idx > 0 {
			prev := tokens[idx-1]
			noSpaceBefore := tok == "," || tok == ")" || tok == ";" || tok == "."
			noSpaceAfter := prev == "(" || prev == "."
			if !noSpaceBefore && !noSpaceAfter {
				b.WriteByte(' ')
			}
		}
		b.WriteString(tok)
	}
	return b.String()
}

func FingerprintSQL(normalized string) string {
	if normalized == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(normalized))
	return hex.EncodeToString(sum[:6])
}

func DetectNPlusOne(spans []otlp.NormalizedSpan, threshold int, maxGapNs uint64) []NPlusOneWarning {
	if threshold <= 0 {
		threshold = DefaultNPlusOneThreshold
	}
	if maxGapNs == 0 {
		maxGapNs = DefaultNPlusOneMaxGapNs
	}

	byID := make(map[string]otlp.NormalizedSpan, len(spans))
	for _, sp := range spans {
		byID[sp.SpanID] = sp
	}

	type groupKey struct {
		parentKey string
		fpHash    string
	}
	type groupData struct {
		normalized string
		spans      []otlp.NormalizedSpan
	}

	groups := make(map[groupKey]*groupData)
	for _, sp := range spans {
		if strings.TrimSpace(sp.DBStatement) == "" {
			continue
		}
		norm := NormalizeSQL(sp.DBStatement)
		if norm == "" {
			continue
		}
		fp := FingerprintSQL(norm)
		pKey := sp.ParentSpanID
		if pKey == "" {
			pKey = "__root__:" + sp.ServiceName
		}
		k := groupKey{parentKey: pKey, fpHash: fp}
		g, ok := groups[k]
		if !ok {
			g = &groupData{normalized: norm}
			groups[k] = g
		}
		g.spans = append(g.spans, sp)
	}

	var warnings []NPlusOneWarning
	for k, g := range groups {
		if len(g.spans) < threshold {
			continue
		}
		sort.Slice(g.spans, func(i, j int) bool {
			if g.spans[i].StartTimeUnixNano != g.spans[j].StartTimeUnixNano {
				return g.spans[i].StartTimeUnixNano < g.spans[j].StartTimeUnixNano
			}
			return g.spans[i].SpanID < g.spans[j].SpanID
		})

		run := []otlp.NormalizedSpan{g.spans[0]}
		prevEnd := g.spans[0].EndTimeUnixNano
		var maxObservedGap uint64

		flushRun := func(items []otlp.NormalizedSpan, observedGap uint64) {
			if len(items) < threshold {
				return
			}
			var totalDur uint64
			spanIDs := make([]string, 0, len(items))
			for _, it := range items {
				totalDur += it.DurationNs
				spanIDs = append(spanIDs, it.SpanID)
			}
			parentName := items[0].Name
			svcName := items[0].ServiceName
			parentSpanID := items[0].ParentSpanID
			if parent, ok := byID[parentSpanID]; ok {
				parentName = parent.Name
				svcName = parent.ServiceName
			}
			warnings = append(warnings, NPlusOneWarning{
				FingerprintHash: k.fpHash,
				NormalizedSQL:   g.normalized,
				SampleSQL:       items[0].DBStatement,
				ParentSpanID:    parentSpanID,
				ParentSpanName:  parentName,
				ServiceName:     svcName,
				Count:           len(items),
				TotalDurationNs: totalDur,
				MaxGapNs:        observedGap,
				SpanIDs:         spanIDs,
			})
		}

		for i := 1; i < len(g.spans); i++ {
			cur := g.spans[i]
			var gap uint64
			if cur.StartTimeUnixNano > prevEnd {
				gap = cur.StartTimeUnixNano - prevEnd
			}
			if gap <= maxGapNs {
				if gap > maxObservedGap {
					maxObservedGap = gap
				}
				run = append(run, cur)
				if cur.EndTimeUnixNano > prevEnd {
					prevEnd = cur.EndTimeUnixNano
				}
			} else {
				flushRun(run, maxObservedGap)
				run = []otlp.NormalizedSpan{cur}
				prevEnd = cur.EndTimeUnixNano
				maxObservedGap = 0
			}
		}
		flushRun(run, maxObservedGap)
	}

	sort.Slice(warnings, func(i, j int) bool {
		if warnings[i].Count != warnings[j].Count {
			return warnings[i].Count > warnings[j].Count
		}
		if warnings[i].TotalDurationNs != warnings[j].TotalDurationNs {
			return warnings[i].TotalDurationNs > warnings[j].TotalDurationNs
		}
		return warnings[i].FingerprintHash < warnings[j].FingerprintHash
	})

	return warnings
}

func isDigit(b byte) bool {
	return b >= '0' && b <= '9'
}

func isHexDigit(b byte) bool {
	return isDigit(b) || (b >= 'a' && b <= 'f') || (b >= 'A' && b <= 'F')
}

func isIdentStart(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || b == '_'
}

func isIdentPart(b byte) bool {
	return isIdentStart(b) || isDigit(b)
}
