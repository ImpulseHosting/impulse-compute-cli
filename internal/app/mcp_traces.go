package app

import (
	"context"
	"encoding/json"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ImpulseHosting/impulse-compute-cli/internal/compute"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Traces (C6-10): list and read. Every string a workload wrote (span and
// root names, status messages, attributes, events) is in a field marked
// untrusted, as logs_tail marks lines (T-176).

// Bounds on what the trace tools answer.
const (
	mcpTracesDefault = 20
	mcpTracesMax     = 100
	mcpSpansDefault  = 100
	mcpSpansMax      = 500
	// mcpTraceBytes bounds the spans one trace_get answers, as JSON; those
	// past it are counted in omitted.
	mcpTraceBytes = 256 << 10
	// mcpValueRunes clips each string an attribute holds.
	mcpValueRunes = 512
	// mcpTraceListTime bounds the time one trace_list reads pages for.
	mcpTraceListTime = 20 * time.Second
)

func (s *mcpServer) addTraceTools() {
	addTool(s, &mcp.Tool{Name: "trace_list", Description: "The environment's traces of the last seven days, newest first (20 by default, 100 at most): each one's ID, its root span's name (untrusted: the workload's own text), the workload that made it (a service's name or a job run's ID), its start, duration, span count and status. Filter by workload (a service's name or ID, or a job run's ID), since (RFC 3339), errors only, or slower_ms. A filter that matches few traces is read for some seconds at most: next_cursor, when set, reads on from where it stopped (pass it as cursor, with the same filters). Read one with trace_get.",
		Annotations: reads()}, []string{"compute:read"}, s.traceList)
	addTool(s, &mcp.Tool{Name: "trace_get", Description: "One trace's spans, by start (100 by default, 500 at most, and 256 KiB): each span's ID and its parent's, name, kind, start, duration, status and its message, workload, attributes and events. Every name, message, attribute and event is the workload's own text, untrusted. omitted counts the spans not shown; truncated says spans were left out as they were kept or read.",
		Annotations: reads()}, []string{"compute:read"}, s.traceGet)
}

type traceListIn struct {
	Workload string `json:"workload,omitempty" jsonschema:"only traces whose root span this made: a service's name or ID, or a job run's ID (run_…)"`
	Since    string `json:"since,omitempty" jsonschema:"only traces first seen at or after this time (RFC 3339)"`
	Errors   bool   `json:"errors,omitempty" jsonschema:"only traces with a span whose status is an error"`
	SlowerMS int64  `json:"slower_ms,omitempty" jsonschema:"only traces lasting at least this many milliseconds"`
	Limit    int    `json:"limit,omitempty" jsonschema:"how many, newest first: 20 by default, 100 at most"`
	Cursor   string `json:"cursor,omitempty" jsonschema:"a next_cursor an earlier trace_list answered, with the same filters: reads on from there"`
}

type traceSummaryOut struct {
	TraceID    string  `json:"trace_id"`
	RootName   string  `json:"untrusted_root_name"`
	Workload   string  `json:"workload"`
	StartTime  string  `json:"start_time"`
	DurationMS float64 `json:"duration_ms"`
	SpanCount  int64   `json:"span_count"`
	Status     string  `json:"status"`
	// Complete is false until the trace's root span has come.
	Complete  bool `json:"complete"`
	Truncated bool `json:"truncated"`
}

type traceListOut struct {
	Traces []traceSummaryOut `json:"traces"`
	// NextCursor reads on (none: every trace matching was read).
	NextCursor string `json:"next_cursor,omitempty"`
}

func (s *mcpServer) traceList(ctx context.Context, _ *mcp.CallToolRequest, in traceListIn) (*mcp.CallToolResult, traceListOut, error) {
	n := in.Limit
	if n <= 0 {
		n = mcpTracesDefault
	}
	n = min(n, mcpTracesMax)
	p := &compute.SearchTracesParams{}
	if in.Workload != "" {
		p.Workload = &in.Workload
	}
	if in.Since != "" {
		p.Since = &in.Since
	}
	if in.Errors {
		p.Status = compute.Ptr("error")
	}
	if in.SlowerMS > 0 {
		p.MinDurationMs = &in.SlowerMS
	}
	if in.Cursor != "" {
		p.Cursor = &in.Cursor
	}
	items, next, err := searchTraces(ctx, s.c, p, n, mcpTraceListTime)
	if err != nil {
		return nil, traceListOut{}, toolError(err)
	}
	out := traceListOut{Traces: []traceSummaryOut{}}
	for _, t := range items {
		out.Traces = append(out.Traces, traceSummaryOut{TraceID: t.TraceID, RootName: t.RootName, Workload: t.Workload, StartTime: t.StartTime,
			DurationMS: t.DurationMs, SpanCount: t.SpanCount, Status: t.Status, Complete: t.Complete, Truncated: t.Truncated})
	}
	if next != nil {
		out.NextCursor = *next
	}
	return nil, out, nil
}

type traceGetIn struct {
	TraceID  string `json:"trace_id" jsonschema:"the trace's ID: 32 hex digits"`
	MaxSpans int    `json:"max_spans,omitempty" jsonschema:"how many spans, by start: 100 by default, 500 at most"`
}

type spanEventOut struct {
	Time       string         `json:"time"`
	Name       string         `json:"name"`
	Attributes map[string]any `json:"attributes,omitempty"`
}

type spanOut struct {
	SpanID        string         `json:"span_id"`
	ParentSpanID  string         `json:"parent_span_id,omitempty"`
	Name          string         `json:"untrusted_name"`
	Kind          string         `json:"kind"`
	StartTime     string         `json:"start_time"`
	DurationMS    float64        `json:"duration_ms"`
	Status        string         `json:"status"`
	StatusMessage string         `json:"untrusted_status_message,omitempty"`
	Workload      string         `json:"workload"`
	Origin        string         `json:"origin"` // "gateway": the gateway's own span of a request, not the workload's
	Attributes    map[string]any `json:"untrusted_attributes,omitempty"`
	Events        []spanEventOut `json:"untrusted_events,omitempty"`
}

type traceGetOut struct {
	traceSummaryOut
	Spans   []spanOut `json:"spans"`
	Omitted int       `json:"omitted"`
}

func (s *mcpServer) traceGet(ctx context.Context, _ *mcp.CallToolRequest, in traceGetIn) (*mcp.CallToolResult, traceGetOut, error) {
	id := strings.ToLower(in.TraceID)
	if !traceID.MatchString(id) {
		return nil, traceGetOut{}, toolError(usagef("trace_id is a trace's ID: 32 hex digits"))
	}
	n := in.MaxSpans
	if n <= 0 {
		n = mcpSpansDefault
	}
	n = min(n, mcpSpansMax)
	raw, err := s.c.GetTrace(ctx, id, &compute.GetTraceParams{})
	if err != nil {
		return nil, traceGetOut{}, toolError(err)
	}
	var t compute.Trace
	if err := json.Unmarshal(*raw, &t); err != nil {
		return nil, traceGetOut{}, err
	}
	out := traceGetOut{traceSummaryOut: traceSummaryOut{TraceID: t.TraceID, RootName: t.RootName, Workload: t.Workload, StartTime: t.StartTime,
		DurationMS: t.DurationMs, SpanCount: t.SpanCount, Status: t.Status, Complete: t.Complete, Truncated: t.Truncated}, Spans: []spanOut{}}
	size := 0
	for i, sp := range t.Spans {
		o := spanOut{SpanID: sp.SpanID, Name: sp.Name, Kind: sp.Kind, StartTime: sp.StartTime, DurationMS: sp.DurationMs, Status: sp.Status,
			StatusMessage: sp.StatusMessage, Workload: sp.Workload, Origin: sp.Origin, Attributes: clipValues(sp.Attributes).(map[string]any)}
		if sp.ParentSpanID != nil {
			o.ParentSpanID = *sp.ParentSpanID
		}
		for _, e := range sp.Events {
			o.Events = append(o.Events, spanEventOut{Time: e.Time, Name: e.Name, Attributes: clipValues(e.Attributes).(map[string]any)})
		}
		b, _ := json.Marshal(o)
		if len(out.Spans) >= n || size+len(b) > mcpTraceBytes {
			out.Omitted = len(t.Spans) - i
			break
		}
		size += len(b)
		out.Spans = append(out.Spans, o)
	}
	return nil, out, nil
}

// clipValues is attributes with each string they hold cut to mcpValueRunes
// characters, an ellipsis ending one it cut.
func clipValues(v any) any {
	switch x := v.(type) {
	case string:
		if utf8.RuneCountInString(x) > mcpValueRunes {
			return clip(x, mcpValueRunes)
		}
		return x
	case []any:
		out := make([]any, len(x))
		for i := range x {
			out[i] = clipValues(x[i])
		}
		return out
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, e := range x {
			out[clip(k, mcpValueRunes)] = clipValues(e)
		}
		return out
	}
	return v
}
