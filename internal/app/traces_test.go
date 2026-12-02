package app

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/ImpulseHosting/impulse-compute-cli/internal/compute"
)

const testTraceID = "4bf92f3577b34da6a3ce929d0e0e4736"

func traceSummary(id, root, workload, status string) map[string]any {
	return map[string]any{"trace_id": id, "root_name": root, "workload": workload, "start_time": "2026-11-16T12:00:00.123456Z", "duration_ms": 412.0,
		"span_count": 5, "units": 5, "status": status, "complete": true, "truncated": false, "first_seen_at": "2026-11-16T12:00:01Z"}
}

// traces lists newest first, going on through short pages (a filter that
// matches few traces answers some) to its limit; text a workload wrote is
// drawn plain.
func TestTracesList(t *testing.T) {
	f := newFake(t)
	f.on("GET /traces", func(w http.ResponseWriter, r *http.Request, _ []byte) {
		switch r.URL.Query().Get("cursor") {
		case "":
			writeJSON(w, 200, map[string]any{"items": []any{traceSummary(testTraceID, "GET /cart\x1b[2J", "web", "error")}, "next_cursor": "c1"})
		case "c1":
			writeJSON(w, 200, map[string]any{"items": []any{}, "next_cursor": "c2"})
		default:
			writeJSON(w, 200, map[string]any{"items": []any{traceSummary(strings.Repeat("ab", 16), "job", "run_01", "ok")}, "next_cursor": nil})
		}
	})
	env := map[string]string{"COMPUTE_API_KEY": goodKey, "COMPUTE_API_URL": f.URL}
	r := cli(t, env, "", "traces", "web", "--errors", "--slower", "250ms", "--limit", "5")
	if r.code != 0 || strings.Contains(r.stdout, "\x1b") || !strings.Contains(r.stdout, "GET /cart?[2J") ||
		!strings.Contains(r.stdout, testTraceID+"  2026-11-16T12:00:00Z") || !strings.Contains(r.stdout, "run_01") {
		t.Fatalf("traces: %+v", r)
	}
	calls := f.called("GET /traces")
	if len(calls) != 3 || !strings.Contains(calls[0].query, "workload=web") || !strings.Contains(calls[0].query, "status=error") ||
		!strings.Contains(calls[0].query, "min_duration_ms=250") || !strings.Contains(calls[0].query, "limit=5") ||
		!strings.Contains(calls[1].query, "cursor=c1") || !strings.Contains(calls[1].query, "limit=4") || !strings.Contains(calls[2].query, "cursor=c2") {
		t.Fatalf("its reads: %+v", calls)
	}
	if r := cli(t, env, "", "--json", "traces", "list"); r.code != 0 || !strings.Contains(r.stdout, `"next_cursor": null`) ||
		!strings.Contains(r.stdout, `"trace_id": "`+testTraceID+`"`) {
		t.Fatalf("traces --json: %+v", r)
	}
	n := len(f.called("GET /traces"))
	for _, args := range [][]string{{"a", "b"}, {"--limit", "0"}, {"--limit", "201"}, {"--slower", "-1s"}, {"--slower", "fast"}} {
		if r := cli(t, env, "", append([]string{"traces"}, args...)...); r.code != 2 {
			t.Errorf("traces %v: %+v", args, r)
		}
	}
	if len(f.called("GET /traces")) != n {
		t.Fatal("a refused list read the traces")
	}
	none := newFake(t)
	none.json("GET /traces", 200, map[string]any{"items": []any{}, "next_cursor": nil})
	if r := cli(t, map[string]string{"COMPUTE_API_KEY": goodKey, "COMPUTE_API_URL": none.URL}, "", "traces"); r.code != 0 || r.stdout != "" ||
		!strings.Contains(r.stderr, "no traces") {
		t.Fatalf("no traces: %+v", r)
	}
}

// traces get draws the waterfall: each span under its parent by start, a
// bar of when it ran, what it came to; --json and --otlp answer the JSON.
func TestTracesGet(t *testing.T) {
	span := func(id, parent, name string, startMS int, ms float64, status string, attrs map[string]any) map[string]any {
		var p any
		if parent != "" {
			p = parent
		}
		if attrs == nil {
			attrs = map[string]any{}
		}
		start := fmt.Sprintf("2026-11-16T12:00:00.%03dZ", startMS)
		origin := "workload"
		if name == "GET" || name == "wake" { // the gateway's own
			origin = "gateway"
		}
		return map[string]any{"span_id": id, "parent_span_id": p, "name": name, "kind": "internal", "start_time": start, "duration_ms": ms,
			"status": status, "status_message": "", "workload": "web", "deployment_id": "dpl_1", "origin": origin, "attributes": attrs,
			"events": []any{}, "links": []any{}}
	}
	trace := traceSummary(testTraceID, "GET", "web", "error")
	trace["spans"] = []any{
		span("0000000000000001", "", "GET", 0, 412, "error", map[string]any{"http.response.status_code": 500}),
		span("0000000000000002", "0000000000000001", "wake", 0, 61, "unset", nil),
		span("0000000000000003", "0000000000000001", "POST /cart", 72, 340, "error", nil),
		span("0000000000000004", "0000000000000003", "SELECT", 90, 96, "unset", nil),
		span("0000000000000005", "0000000000000003", "fetch", 190, 210, "unset", map[string]any{"http.status_code": 503}),
	}
	f := newFake(t)
	f.on("GET /traces/"+testTraceID, func(w http.ResponseWriter, r *http.Request, _ []byte) {
		if r.URL.Query().Get("format") == "otlp" {
			writeJSON(w, 200, map[string]any{"resourceSpans": []any{}})
			return
		}
		writeJSON(w, 200, trace)
	})
	env := map[string]string{"COMPUTE_API_KEY": goodKey, "COMPUTE_API_URL": f.URL}
	r := cli(t, env, "", "traces", "get", strings.ToUpper(testTraceID))
	want := testTraceID + "  GET  web  412 ms  5 spans  error\n" +
		"  GET           web  gateway  [##########################]    412 ms  500 error\n" +
		"  ├ wake        web  gateway  [####                      ]     61 ms\n" +
		"  └ POST /cart  web           [    ######################]    340 ms  error\n" +
		"    ├ SELECT    web           [     #######              ]     96 ms\n" +
		"    └ fetch     web           [           ###############]    210 ms  503\n"
	if r.code != 0 || r.stdout != want {
		t.Fatalf("the waterfall: %+v\nwant\n%s", r, want)
	}
	if r := cli(t, env, "", "traces", "get", testTraceID, "--otlp"); r.code != 0 || !strings.Contains(r.stdout, `"resourceSpans": []`) ||
		!strings.Contains(f.called("GET /traces/" + testTraceID)[1].query, "format=otlp") {
		t.Fatalf("--otlp: %+v", r)
	}
	r = cli(t, env, "", "--json", "traces", "get", testTraceID)
	var got map[string]any
	if err := json.Unmarshal([]byte(r.stdout), &got); err != nil || r.code != 0 || len(got["spans"].([]any)) != 5 {
		t.Fatalf("--json: %+v %v", r, err)
	}
	for _, args := range [][]string{{}, {"xyz"}, {testTraceID, testTraceID}, {testTraceID, "--otlp", "--json"}} {
		if r := cli(t, env, "", append([]string{"traces", "get"}, args...)...); r.code != 2 {
			t.Errorf("traces get %v: %+v", args, r)
		}
	}
}

// Spans whose parents name each other in a ring, or themselves, are drawn
// once each; a parent not among the spans makes a root.
func TestSpanTreeDrawsEachSpanOnce(t *testing.T) {
	var spans []compute.Span
	for i, p := range [][2]string{{"a", "b"}, {"b", "a"}, {"c", "c"}, {"d", "gone"}, {"e", "d"}} {
		parent := p[1]
		spans = append(spans, compute.Span{SpanID: p[0], ParentSpanID: &parent, Name: p[0], StartTime: fmt.Sprintf("2026-11-16T12:00:0%dZ", i)})
	}
	var got []string
	for _, l := range spanTree(spans) {
		got = append(got, l.label)
	}
	if strings.Join(got, ",") != "c,d,└ e,a,└ b" {
		t.Fatalf("%q", got)
	}
}

// tracing shows the settings and the day; --on, --off and --sample change
// them, each sending only what it changes (so no read comes before a
// change); conflicting or out-of-range flags are refused before any call.
func TestTracing(t *testing.T) {
	f := newFake(t)
	enabled, ratio := true, 1.0
	answer := func(w http.ResponseWriter) {
		st := map[string]any{"status": "off", "units_kept": 10, "units_limit": 50000, "resets_at": "2026-11-17T00:00:00Z", "awaiting_restart": 2,
			"effective_sample_ratio": 0}
		if enabled { // the gateways sample a quarter of that, to last the day
			st["status"], st["effective_sample_ratio"] = "on", ratio/4
		}
		writeJSON(w, 200, map[string]any{"enabled": enabled, "sample_ratio": ratio, "export": nil, "state": st})
	}
	f.on("GET /observability/tracing", func(w http.ResponseWriter, _ *http.Request, _ []byte) { answer(w) })
	f.on("PUT /observability/tracing", func(w http.ResponseWriter, _ *http.Request, body []byte) {
		var ch map[string]any
		json.Unmarshal(body, &ch)
		if e, ok := ch["enabled"].(bool); ok {
			enabled = e
		}
		if r, ok := ch["sample_ratio"].(float64); ok {
			ratio = r
		}
		answer(w)
	})
	env := map[string]string{"COMPUTE_API_KEY": goodKey, "COMPUTE_API_URL": f.URL}
	if r := cli(t, env, "", "tracing"); r.code != 0 || r.stdout != "tracing: on, sample ratio 1\n"+
		"requests traced now: a ratio of 0.25, lowered so today's trace units last the day\n"+
		"today: 10 trace units kept of 50000 a day (resets 2026-11-17T00:00:00Z)\n"+
		"2 running instance(s) started while tracing was off: their spans are kept from their next start (a restart or a deploy)\n" {
		t.Fatalf("tracing: %+v", r)
	}
	if r := cli(t, env, "", "tracing", "--off"); r.code != 0 || !strings.HasPrefix(r.stdout, "tracing: off (sample ratio 1 when on)\n") {
		t.Fatalf("tracing --off: %+v", r)
	}
	puts := f.called("PUT /observability/tracing")
	if len(puts) != 1 || string(puts[0].body) != `{"enabled":false}` || puts[0].idem == "" {
		t.Fatalf("its change: %+v", puts)
	}
	gets := len(f.called("GET /observability/tracing"))
	r := cli(t, env, "", "tracing", "--sample", "0.25")
	if puts = f.called("PUT /observability/tracing"); r.code != 0 || len(puts) != 2 || string(puts[1].body) != `{"sample_ratio":0.25}` ||
		!strings.HasPrefix(r.stdout, "tracing: off (sample ratio 0.25 when on)\n") || len(f.called("GET /observability/tracing")) != gets {
		t.Fatalf("tracing --sample: %+v %+v", r, puts)
	}
	r = cli(t, env, "", "tracing", "--on", "--sample", "0.5")
	if puts = f.called("PUT /observability/tracing"); r.code != 0 || len(puts) != 3 || string(puts[2].body) != `{"enabled":true,"sample_ratio":0.5}` ||
		!strings.Contains(r.stdout, "\nrequests traced now: a ratio of 0.125, lowered so today's trace units last the day\n") {
		t.Fatalf("tracing --on --sample: %+v %+v", r, puts)
	}
	n := len(f.called("PUT /observability/tracing")) + len(f.called("GET /observability/tracing"))
	for _, args := range [][]string{{"--on", "--off"}, {"--sample", "1.5"}, {"--sample", "-0.1"}, {"--sample", "NaN"}, {"on"},
		{"--export", "https://collector.example.com", "--no-export"}, {"--header", "Authorization=KEY"}, {"--export", ""},
		{"--export", "https://collector.example.com", "--header", "Authorization"}, {"--export", "https://collector.example.com", "--header", "=KEY"}} {
		if r := cli(t, env, "", append([]string{"tracing"}, args...)...); r.code != 2 {
			t.Errorf("tracing %v: %+v", args, r)
		}
	}
	if len(f.called("PUT /observability/tracing"))+len(f.called("GET /observability/tracing")) != n {
		t.Fatal("refused flags made a call")
	}
}

// tracing --export sets the export, its headers named NAME=SECRET, and says
// how it goes; --no-export sends the null that removes it.
func TestTracingExport(t *testing.T) {
	f := newFake(t)
	state := map[string]any{"status": "on", "units_kept": 10, "units_limit": nil, "resets_at": "2026-11-17T00:00:00Z", "awaiting_restart": 0,
		"effective_sample_ratio": 1}
	var export any
	f.on("PUT /observability/tracing", func(w http.ResponseWriter, _ *http.Request, body []byte) {
		var ch map[string]any
		json.Unmarshal(body, &ch)
		export = nil
		if ex, ok := ch["export"].(map[string]any); ok {
			export = map[string]any{"endpoint": ex["endpoint"].(string) + "/v1/traces", "headers": ex["headers"], "state": map[string]any{
				"status": "delivering", "last_delivered_at": nil, "last_failure": nil, "retry_at": nil,
				"delivered_today": map[string]any{"spans": 0, "units": 0}, "dropped_today": map[string]any{"spans": 0, "units": 0}}}
		}
		writeJSON(w, 200, map[string]any{"enabled": true, "sample_ratio": 1, "export": export, "state": state})
	})
	env := map[string]string{"COMPUTE_API_KEY": goodKey, "COMPUTE_API_URL": f.URL}
	r := cli(t, env, "", "tracing", "--export", "https://collector.example.com", "--header", "Authorization=COLLECTOR_KEY",
		"--header", "X-Scope=SCOPE")
	puts := f.called("PUT /observability/tracing")
	if r.code != 0 || len(puts) != 1 || string(puts[0].body) != `{"export":{"endpoint":"https://collector.example.com","headers":`+
		`[{"name":"Authorization","secret":"COLLECTOR_KEY"},{"name":"X-Scope","secret":"SCOPE"}]}}` ||
		!strings.HasSuffix(r.stdout, "export: https://collector.example.com/v1/traces (Authorization from COLLECTOR_KEY, X-Scope from SCOPE)\n"+
			"  delivering; nothing delivered yet\n  today: 0 spans delivered\n") {
		t.Fatalf("tracing --export: %+v %+v", r, puts)
	}
	r = cli(t, env, "", "tracing", "--no-export")
	if puts = f.called("PUT /observability/tracing"); r.code != 0 || len(puts) != 2 || string(puts[1].body) != `{"export":null}` ||
		strings.Contains(r.stdout, "export:") {
		t.Fatalf("tracing --no-export: %+v %+v", r, puts)
	}
	r = cli(t, env, "", "tracing", "--off", "--no-export")
	if puts = f.called("PUT /observability/tracing"); r.code != 0 || len(puts) != 3 || string(puts[2].body) != `{"enabled":false,"export":null}` {
		t.Fatalf("tracing --off --no-export: %+v %+v", r, puts)
	}
}

// An export's state reads as what it is doing: retrying from when, after
// what; stopped, after what, and what to do; what was not sent today.
func TestTracingExportStates(t *testing.T) {
	for _, c := range []struct {
		state map[string]any
		want  string
	}{
		{map[string]any{"status": "retrying", "last_delivered_at": "2026-11-17T10:00:00Z", "retry_at": "2026-11-17T10:05:00Z",
			"last_failure":    map[string]any{"at": "2026-11-17T10:04:00Z", "reason": "http", "status": 503},
			"delivered_today": map[string]any{"spans": 40, "units": 41}, "dropped_today": map[string]any{"spans": 3, "units": 3}},
			"  retrying from 2026-11-17T10:05:00Z: the collector answered 503 at 2026-11-17T10:04:00Z\n" +
				"  today: 40 spans delivered, 3 not sent (an hour late, or too large for the collector)\n"},
		{map[string]any{"status": "stopped", "last_delivered_at": nil, "retry_at": nil,
			"last_failure":    map[string]any{"at": "2026-11-17T10:04:00Z", "reason": "http", "status": 401},
			"delivered_today": map[string]any{"spans": 0, "units": 0}, "dropped_today": map[string]any{"spans": 0, "units": 0}},
			"  stopped: the collector answered 401 at 2026-11-17T10:04:00Z; once that is put right, set the export again " +
				"(impulse-compute tracing --export URL ...)\n  today: 0 spans delivered\n"},
		{map[string]any{"status": "stopped", "last_delivered_at": nil, "retry_at": nil,
			"last_failure":    map[string]any{"at": "2026-11-17T10:04:00Z", "reason": "secret", "status": nil},
			"delivered_today": map[string]any{"spans": 0, "units": 0}, "dropped_today": map[string]any{"spans": 0, "units": 0}},
			"  stopped: a header's secret is gone, no longer cloaked to the collector, or no longer opens at 2026-11-17T10:04:00Z"},
		{map[string]any{"status": "delivering", "last_delivered_at": "2026-11-17T10:00:00Z", "retry_at": nil, "last_failure": nil,
			"delivered_today": map[string]any{"spans": 12, "units": 12}, "dropped_today": map[string]any{"spans": 0, "units": 0}},
			"  delivering; last delivered 2026-11-17T10:00:00Z\n  today: 12 spans delivered\n"},
	} {
		f := newFake(t)
		f.json("GET /observability/tracing", 200, map[string]any{"enabled": true, "sample_ratio": 1, "state": map[string]any{"status": "on",
			"units_kept": 1, "units_limit": nil, "resets_at": "2026-11-17T00:00:00Z", "awaiting_restart": 0, "effective_sample_ratio": 1},
			"export": map[string]any{"endpoint": "https://collector.example.com/v1/traces", "headers": []any{}, "state": c.state}})
		r := cli(t, map[string]string{"COMPUTE_API_KEY": goodKey, "COMPUTE_API_URL": f.URL}, "", "tracing")
		if r.code != 0 || !strings.Contains(r.stdout, "export: https://collector.example.com/v1/traces\n"+c.want) {
			t.Errorf("%v: %+v", c.state["status"], r)
		}
	}
}

// JSON written for a terminal has its C1 controls and reordering characters
// escaped, and reads back the same.
func TestTerminalSafeJSON(t *testing.T) {
	name := "a" + string(rune(0x9b)) + "2J" + string(rune(0x202e)) + "b é ├"
	b := terminalSafeJSON(must(json.Marshal(map[string]string{"name": name})))
	var back map[string]string
	if err := json.Unmarshal(b, &back); err != nil || back["name"] != name || strings.ContainsRune(string(b), 0x9b) ||
		strings.ContainsRune(string(b), 0x202e) || !strings.Contains(string(b), "é ├") {
		t.Fatalf("%q %v", b, err)
	}
	if plain := []byte(`{"a":"b"}`); &terminalSafeJSON(plain)[0] != &plain[0] {
		t.Fatal("JSON with nothing to escape was copied")
	}
}

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

// The waterfall orders spans by their start as times: the API trims a
// time's fraction, so 100 ms (".1Z") comes before 150 ms (".15Z").
func TestWaterfallOrdersByTime(t *testing.T) {
	root := "r"
	spans := []compute.Span{{SpanID: "r", Name: "root", StartTime: "2026-11-16T12:00:00Z"},
		{SpanID: "b", ParentSpanID: &root, Name: "second", StartTime: "2026-11-16T12:00:00.15Z"},
		{SpanID: "a", ParentSpanID: &root, Name: "first", StartTime: "2026-11-16T12:00:00.1Z"}}
	var got []string
	for _, l := range spanTree(spans) {
		got = append(got, l.span.Name)
	}
	if strings.Join(got, ",") != "root,first,second" {
		t.Fatalf("%v", got)
	}
}

// A list stops reading at its time, keeps the cursor, and says so.
func TestTracesListStopsAtItsTime(t *testing.T) {
	f := newFake(t)
	f.on("GET /traces", func(w http.ResponseWriter, r *http.Request, _ []byte) {
		writeJSON(w, 200, map[string]any{"items": []any{}, "next_cursor": "more-" + r.URL.Query().Get("cursor")})
	})
	saved := traceListTime
	traceListTime = time.Nanosecond
	defer func() { traceListTime = saved }()
	env := map[string]string{"COMPUTE_API_KEY": goodKey, "COMPUTE_API_URL": f.URL}
	r := cli(t, env, "", "traces", "list", "--slower", "1s")
	if r.code != 0 || r.stdout != "" || !strings.Contains(r.stderr, "older ones may match") || len(f.called("GET /traces")) != 1 {
		t.Fatalf("%+v, %d reads", r, len(f.called("GET /traces")))
	}
	if r := cli(t, env, "", "--json", "traces", "list"); r.code != 0 || !strings.Contains(r.stdout, `"next_cursor": "more-"`) {
		t.Fatalf("--json: %+v", r)
	}
}
