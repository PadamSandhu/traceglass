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
			for i < n && raw[i] != '\'' {
				i++
			}
			if i < n {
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
		if isDigit(ch) {
			for i < n && (isDigit(raw[i]) || raw[i] == '.') {
				i++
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

