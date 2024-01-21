package otlp

import (
	"encoding/json"
	"errors"
	"io"
	"strings"
)

var (
	ErrInvalidPayload = errors.New("invalid otlp json payload")
	ErrMissingTraceID = errors.New("span missing traceId or spanId")
)

func DecodeTraceRequest(r io.Reader) ([]NormalizedSpan, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return nil, err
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
				traceID := strings.TrimSpace(sp.TraceID)
				spanID := strings.TrimSpace(sp.SpanID)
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
				out = append(out, NormalizedSpan{
					TraceID:           traceID,
					SpanID:            spanID,
					ParentSpanID:      strings.TrimSpace(sp.ParentSpanID),
					ServiceName:       svcName,
					ScopeName:         ss.Scope.Name,
					Name:              sp.Name,
					Kind:              spanKindLabel(sp.Kind),
					StartTimeUnixNano: startNs,
					EndTimeUnixNano:   endNs,
					DurationNs:        durNs,
					StatusCode:        spanStatusLabel(int(sp.Status.Code)),
					StatusMessage:     sp.Status.Message,
					Attributes:        attrs,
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
		m[k] = v
	}
	for _, kv := range spanKVs {
		if kv.Key == "" {
			continue
		}
		m[kv.Key] = kv.Value.String()
	}
	return m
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
