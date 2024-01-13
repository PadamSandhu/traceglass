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

type RawSpan struct {
	TraceID           string     `json:"traceId"`
	SpanID            string     `json:"spanId"`
	ParentSpanID      string     `json:"parentSpanId"`
	Name              string     `json:"name"`
	Kind              int        `json:"kind"`
	StartTimeUnixNano FlexUint64 `json:"startTimeUnixNano"`
	EndTimeUnixNano   FlexUint64 `json:"endTimeUnixNano"`
	Attributes        []KeyValue `json:"attributes"`
	Status            SpanStatus `json:"status"`
}

type SpanStatus struct {
	Message string `json:"message"`
	Code    int    `json:"code"`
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
	DBStatement       string            `json:"dbStatement,omitempty"`
	DBSystem          string            `json:"dbSystem,omitempty"`
	HTTPRoute         string            `json:"httpRoute,omitempty"`
	HTTPMethod        string            `json:"httpMethod,omitempty"`
	HTTPStatusCode    int               `json:"httpStatusCode,omitempty"`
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

type NormalizedLog struct {
	TraceID      string            `json:"traceId"`
	SpanID       string            `json:"spanId,omitempty"`
	ServiceName  string            `json:"serviceName"`
	TimeUnixNano uint64            `json:"timeUnixNano"`
	Severity     string            `json:"severity"`
	Body         string            `json:"body"`
	Attributes   map[string]string `json:"attributes,omitempty"`
}
