package analyzer

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"unicode"
)

var sqlKeywords = map[string]bool{
	"SELECT": true, "FROM": true, "WHERE": true, "AND": true, "OR": true,
	"NOT": true, "IN": true, "IS": true, "NULL": true, "INSERT": true,
	"INTO": true, "VALUES": true, "UPDATE": true, "SET": true, "DELETE": true,
	"JOIN": true, "LEFT": true, "RIGHT": true, "INNER": true, "OUTER": true,
	"ON": true, "AS": true, "ORDER": true, "BY": true, "GROUP": true,
	"HAVING": true, "LIMIT": true, "OFFSET": true,
}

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
		tokens = append(tokens, string(ch))
		i++
	}
	return formatSQLTokens(tokens)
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

func isDigit(b byte) bool { return b >= '0' && b <= '9' }
func isIdentStart(b byte) bool { return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || b == '_' }
func isIdentPart(b byte) bool { return isIdentStart(b) || isDigit(b) }
