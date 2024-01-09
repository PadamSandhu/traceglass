package otlp

import (
	"fmt"
	"strconv"
)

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
	StartTimeUnixNano uint64     `json:"startTimeUnixNano,string"`
	EndTimeUnixNano   uint64     `json:"endTimeUnixNano,string"`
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
	StringValue *string  `json:"stringValue,omitempty"`
	IntValue    *int64   `json:"intValue,omitempty,string"`
	DoubleValue *float64 `json:"doubleValue,omitempty"`
	BoolValue   *bool    `json:"boolValue,omitempty"`
}

func (a AnyValue) String() string {
	switch {
	case a.StringValue != nil:
		return *a.StringValue
	case a.IntValue != nil:
		return strconv.FormatInt(*a.IntValue, 10)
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
