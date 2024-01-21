package otlp

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

type FlexUint64 uint64

func (f *FlexUint64) UnmarshalJSON(data []byte) error {
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "" || trimmed == "null" {
		*f = 0
		return nil
	}
	if strings.HasPrefix(trimmed, "\"") && strings.HasSuffix(trimmed, "\"") {
		unquoted, err := strconv.Unquote(trimmed)
		if err != nil {
			return err
		}
		if unquoted == "" {
			*f = 0
			return nil
		}
		v, err := strconv.ParseUint(unquoted, 10, 64)
		if err != nil {
			return err
		}
		*f = FlexUint64(v)
		return nil
	}
	v, err := strconv.ParseUint(trimmed, 10, 64)
	if err != nil {
		return err
	}
	*f = FlexUint64(v)
	return nil
}

type FlexInt64 int64

func (f *FlexInt64) UnmarshalJSON(data []byte) error {
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "" || trimmed == "null" {
		*f = 0
		return nil
	}
	if strings.HasPrefix(trimmed, "\"") && strings.HasSuffix(trimmed, "\"") {
		unquoted, err := strconv.Unquote(trimmed)
		if err != nil {
			return err
		}
		v, err := strconv.ParseInt(unquoted, 10, 64)
		if err != nil {
			return err
		}
		*f = FlexInt64(v)
		return nil
	}
	v, err := strconv.ParseInt(trimmed, 10, 64)
	if err != nil {
		return err
	}
	*f = FlexInt64(v)
	return nil
}

type FlexStatusCode int

func (f *FlexStatusCode) UnmarshalJSON(data []byte) error {
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "" || trimmed == "null" {
		*f = 0
		return nil
	}
	if strings.HasPrefix(trimmed, "\"") {
		var s string
		if err := json.Unmarshal(data, &s); err != nil {
			return err
		}
		switch strings.ToUpper(strings.TrimSpace(s)) {
		case "STATUS_CODE_OK", "OK", "1":
			*f = 1
		case "STATUS_CODE_ERROR", "ERROR", "2":
			*f = 2
		default:
			*f = 0
		}
		return nil
	}
	var v int
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	*f = FlexStatusCode(v)
	return nil
}

type ExportTraceServiceRequest struct {
	ResourceSpans []ResourceSpans `json:"resourceSpans"`
}

type ResourceSpans struct {
	Resource   Resource     `json:"resource"`
	ScopeSpans []ScopeSpans `json:"scopeSpans"`
}

type Resource struct {
	Attributes []KeyValue `json:"attributes"`
}

type ScopeSpans struct {
	Scope InstrumentationScope `json:"scope"`
	Spans []RawSpan            `json:"spans"`
}

type InstrumentationScope struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

type RawSpan struct {
	TraceID           string     `json:"traceId"`
	SpanID            string     `json:"spanId"`
	ParentSpanID      string     `json:"parentSpanId"`
	Name              string     `json:"name"`
	Kind              int        `json:"kind"`
	StartTimeUnixNano FlexUint64 `json:"startTimeUnixNano"`
	EndTimeUnixNano   FlexUint64 `json:"endTimeUnixNano"`
	Attributes        []KeyValue `json:"attributes"`
	Events            []RawEvent `json:"events"`
	Status            SpanStatus `json:"status"`
}

type RawEvent struct {
	TimeUnixNano FlexUint64 `json:"timeUnixNano"`
	Name         string     `json:"name"`
	Attributes   []KeyValue `json:"attributes"`
}

type SpanStatus struct {
	Message string         `json:"message"`
	Code    FlexStatusCode `json:"code"`
}

type ExportLogsServiceRequest struct {
	ResourceLogs []ResourceLogs `json:"resourceLogs"`
}

type ResourceLogs struct {
	Resource  Resource    `json:"resource"`
	ScopeLogs []ScopeLogs `json:"scopeLogs"`
}

type ScopeLogs struct {
	Scope      InstrumentationScope `json:"scope"`
	LogRecords []RawLogRecord       `json:"logRecords"`
}

type RawLogRecord struct {
	TimeUnixNano         FlexUint64 `json:"timeUnixNano"`
	ObservedTimeUnixNano FlexUint64 `json:"observedTimeUnixNano"`
	SeverityNumber       int        `json:"severityNumber"`
	SeverityText         string     `json:"severityText"`
	Body                 AnyValue   `json:"body"`
	Attributes           []KeyValue `json:"attributes"`
	TraceID              string     `json:"traceId"`
	SpanID               string     `json:"spanId"`
}

type KeyValue struct {
	Key   string   `json:"key"`
	Value AnyValue `json:"value"`
}

type AnyValue struct {
	StringValue *string    `json:"stringValue,omitempty"`
	IntValue    *FlexInt64 `json:"intValue,omitempty"`
	DoubleValue *float64   `json:"doubleValue,omitempty"`
	BoolValue   *bool      `json:"boolValue,omitempty"`
}

func (a AnyValue) String() string {
	switch {
	case a.StringValue != nil:
		return *a.StringValue
	case a.IntValue != nil:
		return strconv.FormatInt(int64(*a.IntValue), 10)
	case a.DoubleValue != nil:
		return strconv.FormatFloat(*a.DoubleValue, 'f', -1, 64)
	case a.BoolValue != nil:
		return fmt.Sprintf("%t", *a.BoolValue)
	default:
		return ""
	}
}

type SpanEvent struct {
	TimeUnixNano uint64            `json:"timeUnixNano"`
	Name         string            `json:"name"`
	Attributes   map[string]string `json:"attributes,omitempty"`
}

type NormalizedSpan struct {
	TraceID           string            `json:"traceId"`
	SpanID            string            `json:"spanId"`
	ParentSpanID      string            `json:"parentSpanId,omitempty"`
	ServiceName       string            `json:"serviceName"`
	ScopeName         string            `json:"scopeName,omitempty"`
	Name              string            `json:"name"`
	Kind              string            `json:"kind"`
	StartTimeUnixNano uint64            `json:"startTimeUnixNano"`
	EndTimeUnixNano   uint64            `json:"endTimeUnixNano"`
	DurationNs        uint64            `json:"durationNs"`
	StatusCode        string            `json:"statusCode"`
	StatusMessage     string            `json:"statusMessage,omitempty"`
	Attributes        map[string]string `json:"attributes,omitempty"`
	Events            []SpanEvent       `json:"events,omitempty"`
	DBStatement       string            `json:"dbStatement,omitempty"`
	DBSystem          string            `json:"dbSystem,omitempty"`
	HTTPRoute         string            `json:"httpRoute,omitempty"`
	HTTPMethod        string            `json:"httpMethod,omitempty"`
	HTTPStatusCode    int               `json:"httpStatusCode,omitempty"`
}

type NormalizedLog struct {
	TraceID      string            `json:"traceId"`
	SpanID       string            `json:"spanId,omitempty"`
	ServiceName  string            `json:"serviceName"`
	TimeUnixNano uint64            `json:"timeUnixNano"`
	Severity     string            `json:"severity"`
	Body         string            `json:"body"`
	Attributes   map[string]string `json:"attributes,omitempty"`
}
