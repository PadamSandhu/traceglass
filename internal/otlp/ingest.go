package otlp

import (
	"encoding/json"
	"errors"
	"io"
	"strconv"
	"strings"
)

const maxIngestBytes = 16 << 20

var (
	ErrInvalidPayload = errors.New("invalid otlp json payload")
	ErrMissingTraceID = errors.New("span missing traceId or spanId")
)

func DecodeTraceRequest(r io.Reader) ([]NormalizedSpan, error) {
	limited := io.LimitReader(r, maxIngestBytes+1)
	raw, err := io.ReadAll(limited)
	if err != nil {
		return nil, err
	}
	if len(raw) > maxIngestBytes {
		return nil, errors.New("payload exceeds 16MB limit")
	}

	var req ExportTraceServiceRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		return nil, ErrInvalidPayload
	}

	var out []NormalizedSpan
	for _, rs := range req.ResourceSpans {
		resAttrs := flattenAttributes(rs.Resource.Attributes)
		svcName := resAttrs["service.name"]
		if svcName == "" {
			svcName = "unknown-service"
		}

		for _, ss := range rs.ScopeSpans {
			for _, sp := range ss.Spans {
				traceID := normalizeHexID(sp.TraceID)
				spanID := normalizeHexID(sp.SpanID)
				if traceID == "" || spanID == "" {
					return nil, ErrMissingTraceID
				}

				attrs := mergeAttributes(resAttrs, sp.Attributes)
				startNs := uint64(sp.StartTimeUnixNano)
				endNs := uint64(sp.EndTimeUnixNano)
				var durNs uint64
				if endNs >= startNs {
					durNs = endNs - startNs
				}

				httpStatus := 0
				if codeStr := firstNonEmpty(attrs["http.status_code"], attrs["http.response.status_code"]); codeStr != "" {
					if parsed, convErr := strconv.Atoi(codeStr); convErr == nil {
						httpStatus = parsed
					}
				}

				statusCode := spanStatusLabel(int(sp.Status.Code))
				if statusCode == "UNSET" && httpStatus >= 500 {
					statusCode = "ERROR"
				}

				events := make([]SpanEvent, 0, len(sp.Events))
				for _, ev := range sp.Events {
					events = append(events, SpanEvent{
						TimeUnixNano: uint64(ev.TimeUnixNano),
						Name:         ev.Name,
						Attributes:   flattenAttributes(ev.Attributes),
					})
				}

				out = append(out, NormalizedSpan{
					TraceID:           traceID,
					SpanID:            spanID,
					ParentSpanID:      normalizeHexID(sp.ParentSpanID),
					ServiceName:       svcName,
					ScopeName:         ss.Scope.Name,
					Name:              sp.Name,
					Kind:              spanKindLabel(sp.Kind),
					StartTimeUnixNano: startNs,
					EndTimeUnixNano:   endNs,
					DurationNs:        durNs,
					StatusCode:        statusCode,
					StatusMessage:     sp.Status.Message,
					Attributes:        attrs,
					Events:            events,
					DBStatement:       attrs["db.statement"],
					DBSystem:          attrs["db.system"],
					HTTPRoute:         firstNonEmpty(attrs["http.route"], attrs["url.path"], attrs["http.target"]),
					HTTPMethod:        firstNonEmpty(attrs["http.method"], attrs["http.request.method"]),
					HTTPStatusCode:    httpStatus,
				})
			}
		}
	}
	return out, nil
}

func DecodeLogsRequest(r io.Reader) ([]NormalizedLog, error) {
	limited := io.LimitReader(r, maxIngestBytes+1)
	raw, err := io.ReadAll(limited)
	if err != nil {
		return nil, err
	}
	if len(raw) > maxIngestBytes {
		return nil, errors.New("payload exceeds 16MB limit")
	}

	var req ExportLogsServiceRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		return nil, ErrInvalidPayload
	}

	var out []NormalizedLog
	for _, rl := range req.ResourceLogs {
		resAttrs := flattenAttributes(rl.Resource.Attributes)
		svcName := resAttrs["service.name"]
		if svcName == "" {
			svcName = "unknown-service"
		}

		for _, sl := range rl.ScopeLogs {
			for _, rec := range sl.LogRecords {
				traceID := normalizeHexID(rec.TraceID)
				if traceID == "" {
					continue
				}
				ts := uint64(rec.TimeUnixNano)
				if ts == 0 {
					ts = uint64(rec.ObservedTimeUnixNano)
				}
				sev := strings.ToUpper(strings.TrimSpace(rec.SeverityText))
				if sev == "" {
					sev = severityLabel(rec.SeverityNumber)
				}
				out = append(out, NormalizedLog{
					TraceID:      traceID,
					SpanID:       normalizeHexID(rec.SpanID),
					ServiceName:  svcName,
					TimeUnixNano: ts,
					Severity:     sev,
					Body:         rec.Body.String(),
					Attributes:   mergeAttributes(resAttrs, rec.Attributes),
				})
			}
		}
	}
	return out, nil
}

func flattenAttributes(kvs []KeyValue) map[string]string {
	if len(kvs) == 0 {
		return nil
	}
	m := make(map[string]string, len(kvs))
	for _, kv := range kvs {
		if kv.Key == "" {
			continue
		}
		m[kv.Key] = kv.Value.String()
	}
	return m
}

func mergeAttributes(resourceAttrs map[string]string, spanKVs []KeyValue) map[string]string {
	if len(resourceAttrs) == 0 && len(spanKVs) == 0 {
		return nil
	}
	m := make(map[string]string, len(resourceAttrs)+len(spanKVs))
	for k, v := range resourceAttrs {
		if k != "service.name" {
			m[k] = v
		}
	}
	for _, kv := range spanKVs {
		if kv.Key == "" {
			continue
		}
		m[kv.Key] = kv.Value.String()
	}
	if len(m) == 0 {
		return nil
	}
	return m
}

func normalizeHexID(raw string) string {
	cleaned := strings.ToLower(strings.TrimSpace(raw))
	if cleaned == "" || strings.Trim(cleaned, "0") == "" {
		return ""
	}
	return cleaned
}

func spanKindLabel(kind int) string {
	switch kind {
	case 1:
		return "INTERNAL"
	case 2:
		return "SERVER"
	case 3:
		return "CLIENT"
	case 4:
		return "PRODUCER"
	case 5:
		return "CONSUMER"
	default:
		return "UNSPECIFIED"
	}
}

func spanStatusLabel(code int) string {
	switch code {
	case 1:
		return "OK"
	case 2:
		return "ERROR"
	default:
		return "UNSET"
	}
}

func severityLabel(num int) string {
	switch {
	case num >= 21:
		return "FATAL"
	case num >= 17:
		return "ERROR"
	case num >= 13:
		return "WARN"
	case num >= 9:
		return "INFO"
	case num >= 5:
		return "DEBUG"
	default:
		return "TRACE"
	}
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
