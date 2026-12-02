package app

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/ImpulseHosting/impulse-compute-cli/internal/compute"
)

// traceID is a trace's ID as the API names it.
var traceID = regexp.MustCompile(`^[0-9a-f]{32}$`)

// traceListTime bounds the time one list reads pages for: a filter that
// matches few traces answers short pages (an hour of the retention at most
// each, within the API's own few seconds), and the list goes on until it has
// its traces, the retention ends, or this time does (and it says so).
var traceListTime = 60 * time.Second

// traces lists the environment's traces, or shows one: `traces [WORKLOAD]`,
// `traces list [WORKLOAD]`, `traces get TRACE_ID`.
func (a *app) traces(args []string) error {
	if len(args) > 0 && isHelp(args[0]) {
		a.subHelp("traces", map[string]func([]string) error{"list": nil, "get": nil})
		return errHelp
	}
	if len(args) > 0 && args[0] == "get" {
		return a.traceGet(args[1:])
	}
	if len(args) > 0 && args[0] == "list" {
		args = args[1:]
	}
	return a.traceList(args)
}

func (a *app) traceList(args []string) error {
	fs := a.flags("traces list")
	since := fs.String("since", "", "traces first seen at or after this time (RFC 3339)")
	errs := fs.Bool("errors", false, "only traces with an error")
	slower := fs.Duration("slower", 0, "only traces lasting at least this long (for example 250ms)")
	limit := fs.Int64("limit", 50, "how many, newest first (1 to 200)")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) > 1 {
		return usagef("traces takes at most one workload: a service's name or ID, or a job run's ID")
	}
	if *limit < 1 || *limit > 200 {
		return usagef("--limit takes 1 to 200")
	}
	if *slower < 0 {
		return usagef("--slower takes a duration of 0 or more")
	}
	c, _, err := a.client()
	if err != nil {
		return err
	}
	p := &compute.SearchTracesParams{}
	if len(pos) == 1 {
		p.Workload = compute.Ptr(pos[0])
	}
	if *since != "" {
		p.Since = since
	}
	if *errs {
		p.Status = compute.Ptr("error")
	}
	if *slower > 0 {
		p.MinDurationMs = compute.Ptr(slower.Milliseconds())
	}
	items, next, err := searchTraces(a.ctx, c, p, int(*limit), traceListTime)
	if err != nil {
		return err
	}
	if a.json {
		return a.printTerminalJSON(map[string]any{"items": items, "next_cursor": next})
	}
	more := next != nil && *next != ""
	switch {
	case len(items) == 0 && more:
		a.say("no traces in what %s of reading covered: older ones may match; narrow the search with --since", traceListTime)
		return nil
	case len(items) == 0:
		a.say("no traces (kept seven days; see impulse-compute tracing)")
		return nil
	case more && len(items) < int(*limit):
		defer a.say("(stopped after %s of reading: older traces may match; narrow the search with --since)", traceListTime)
	}
	var rows [][]string
	for _, t := range items {
		rows = append(rows, []string{t.TraceID, shortTime(t.StartTime), clip(plain(t.RootName), 40), clip(plain(t.Workload), 32),
			millis(t.DurationMs), strconv.FormatInt(t.SpanCount, 10), traceMarks(t.Status, t.Complete, t.Truncated)})
	}
	a.table([]string{"TRACE", "STARTED", "ROOT", "WORKLOAD", "DURATION", "SPANS", "STATUS"}, rows)
	return nil
}

func (a *app) traceGet(args []string) error {
	fs := a.flags("traces get")
	asOTLP := fs.Bool("otlp", false, "the spans as OTLP JSON, for tools that read it (Jaeger, Perfetto)")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 1 || !traceID.MatchString(strings.ToLower(pos[0])) {
		return usagef("traces get takes a trace's ID: 32 hex digits")
	}
	if *asOTLP && a.json {
		return usagef("--otlp and --json are two answers: give one")
	}
	c, _, err := a.client()
	if err != nil {
		return err
	}
	p := &compute.GetTraceParams{}
	if *asOTLP {
		p.Format = compute.Ptr("otlp")
	}
	raw, err := c.GetTrace(a.ctx, strings.ToLower(pos[0]), p)
	if err != nil {
		return err
	}
	if *asOTLP || a.json {
		var b bytes.Buffer
		if err := json.Indent(&b, *raw, "", "  "); err != nil {
			return err
		}
		b.WriteByte('\n')
		_, err := a.out().Write(terminalSafeJSON(b.Bytes()))
		return err
	}
	var t compute.Trace
	if err := json.Unmarshal(*raw, &t); err != nil {
		return err
	}
	a.waterfall(t)
	return nil
}

// waterfall draws a trace: a line for the trace, then each span under its
// parent, by start, with a bar of when it ran.
func (a *app) waterfall(t compute.Trace) {
	w := a.out()
	fmt.Fprintf(w, "%s  %s  %s  %s  %d spans  %s\n", t.TraceID, plain(t.RootName), plain(t.Workload), millis(t.DurationMs), t.SpanCount,
		traceMarks(t.Status, t.Complete, t.Truncated))
	if len(t.Spans) == 0 {
		return
	}
	lines := spanTree(t.Spans)
	from, to := spanWindow(t.Spans)
	nameW, workW, byW := 0, 0, 0
	for _, l := range lines {
		nameW = max(nameW, utf8.RuneCountInString(l.label))
		workW = max(workW, utf8.RuneCountInString(l.workload))
		byW = max(byW, len(l.by))
	}
	for _, l := range lines {
		work := pad(l.workload, workW)
		if byW > 0 { // the gateway's own spans are marked, where it made any
			work += "  " + pad(l.by, byW)
		}
		line := fmt.Sprintf("  %s  %s  [%s]  %8s  %s", pad(l.label, nameW), work, bar(l.span, from, to, 26),
			millis(l.span.DurationMs), spanOutcome(l.span))
		fmt.Fprintln(w, strings.TrimRight(line, " "))
	}
}

// spanLine is a span as the waterfall draws it: its tree's prefix and name,
// and its workload, each made plain; by is "gateway" for a span the gateway
// made.
type spanLine struct {
	span                compute.Span
	label, workload, by string
}

// maxTreeDepth bounds a waterfall's indent: deeper spans are drawn at it.
const maxTreeDepth = 12

// spanTree orders spans as a tree: each under its parent, by start; a span
// whose parent is not among them is a root. Each span is drawn once,
// whatever its parents say (a workload can name any).
func spanTree(spans []compute.Span) []spanLine {
	byID := map[string]int{}
	for i, s := range spans {
		if _, ok := byID[s.SpanID]; !ok {
			byID[s.SpanID] = i
		}
	}
	children := map[string][]int{}
	var roots []int
	for i, s := range spans {
		if s.ParentSpanID != nil {
			if _, ok := byID[*s.ParentSpanID]; ok && *s.ParentSpanID != s.SpanID {
				children[*s.ParentSpanID] = append(children[*s.ParentSpanID], i)
				continue
			}
		}
		roots = append(roots, i)
	}
	// By start as times (the API trims a time's fraction: its strings do not
	// sort), a time that does not read last.
	starts := make([]time.Time, len(spans))
	for i, s := range spans {
		t, err := time.Parse(time.RFC3339Nano, s.StartTime)
		if err != nil {
			t = time.Unix(1<<62, 0)
		}
		starts[i] = t
	}
	byStart := func(ix []int) {
		sort.SliceStable(ix, func(x, y int) bool { return starts[ix[x]].Before(starts[ix[y]]) })
	}
	byStart(roots)
	var out []spanLine
	drawn := make([]bool, len(spans))
	var walk func(i int, prefix string, last, root bool, depth int)
	walk = func(i int, prefix string, last, root bool, depth int) {
		if drawn[i] {
			return
		}
		drawn[i] = true
		s := spans[i]
		branch, more := "", prefix
		if !root {
			branch, more = prefix+"├ ", prefix+"│ "
			if last {
				branch, more = prefix+"└ ", prefix+"  "
			}
		}
		if depth >= maxTreeDepth {
			more = prefix
		}
		by := ""
		if s.Origin == "gateway" {
			by = "gateway"
		}
		out = append(out, spanLine{span: s, label: branch + clip(plain(s.Name), 48), workload: clip(plain(s.Workload), 24), by: by})
		kids := children[s.SpanID]
		byStart(kids)
		for k, c := range kids {
			walk(c, more, k == len(kids)-1, false, depth+1)
		}
	}
	for _, r := range roots {
		walk(r, "", true, true, 0)
	}
	// Spans whose parents name each other in a ring reach no root: each is
	// drawn as one.
	for i := range spans {
		walk(i, "", true, true, 0)
	}
	return out
}

// spanWindow is when a trace's spans ran: the first start, the last end.
func spanWindow(spans []compute.Span) (from, to time.Time) {
	for i, s := range spans {
		start, err := time.Parse(time.RFC3339Nano, s.StartTime)
		if err != nil {
			continue
		}
		end := start.Add(time.Duration(s.DurationMs * float64(time.Millisecond)))
		if i == 0 || start.Before(from) {
			from = start
		}
		if end.After(to) {
			to = end
		}
	}
	return from, to
}

// bar is when a span ran within the trace's window, in width cells (one at
// least).
func bar(s compute.Span, from, to time.Time, width int) string {
	start, err := time.Parse(time.RFC3339Nano, s.StartTime)
	total := to.Sub(from)
	if err != nil || total <= 0 {
		return strings.Repeat("#", width)
	}
	cell := func(at time.Time) float64 { return float64(at.Sub(from)) / float64(total) * float64(width) }
	end := start.Add(time.Duration(s.DurationMs * float64(time.Millisecond)))
	a := min(max(int(math.Floor(cell(start))), 0), width-1)
	b := min(max(int(math.Ceil(cell(end))), a+1), width)
	return strings.Repeat(" ", a) + strings.Repeat("#", b-a) + strings.Repeat(" ", width-b)
}

// spanOutcome is what a span came to: its HTTP status where it has one, and
// "error" where its status is one.
func spanOutcome(s compute.Span) string {
	var out []string
	for _, k := range []string{"http.response.status_code", "http.status_code"} {
		if v, ok := s.Attributes[k].(float64); ok && v == math.Trunc(v) && v >= 100 && v <= 999 {
			out = append(out, strconv.Itoa(int(v)))
			break
		}
	}
	if s.Status == "error" {
		out = append(out, "error")
	}
	return strings.Join(out, " ")
}

// traceMarks is a trace's status, and whether its root has not come or
// spans were left out.
func traceMarks(status string, complete, truncated bool) string {
	out := status
	if !complete {
		out += ", incomplete"
	}
	if truncated {
		out += ", truncated"
	}
	return out
}

// searchTraces reads pages of traces matching p until it has limit of them,
// the list ends, or within has passed: the traces and the cursor where it
// stopped (nil: the end).
func searchTraces(ctx context.Context, c *compute.Client, p *compute.SearchTracesParams, limit int,
	within time.Duration) ([]compute.TraceSummary, *string, error) {
	items := []compute.TraceSummary{}
	deadline := time.Now().Add(within)
	for {
		p.Limit = compute.Ptr(int64(limit - len(items)))
		page, err := c.SearchTraces(ctx, p)
		if err != nil {
			return nil, nil, err
		}
		items = append(items, page.Items...)
		next := page.NextCursor
		if next == nil || *next == "" {
			return items, nil, nil
		}
		if len(items) >= limit || !time.Now().Before(deadline) {
			return items, next, nil
		}
		p.Cursor = next
	}
}

// terminalSafeJSON is JSON with the characters a terminal may act on that
// JSON leaves as they are (C1 controls, and those that reorder text) written
// as escapes: the same JSON, read back.
func terminalSafeJSON(b []byte) []byte {
	const digits = "0123456789abcdef"
	var out []byte
	for i := 0; i < len(b); {
		r, n := utf8.DecodeRune(b[i:])
		if r >= 0x80 && unsafeRune(r) {
			if out == nil {
				out = append(make([]byte, 0, len(b)+32), b[:i]...)
			}
			out = append(out, '\\', 'u', digits[r>>12&15], digits[r>>8&15], digits[r>>4&15], digits[r&15])
		} else if out != nil {
			out = append(out, b[i:i+n]...)
		}
		i += n
	}
	if out == nil {
		return b
	}
	return out
}

// unsafeRune is a character a terminal may act on rather than draw: a
// control (C0 and C1, and DEL), or one that reorders text.
func unsafeRune(r rune) bool {
	return unicode.IsControl(r) || r == 0x061c || r == 0x200e || r == 0x200f || r >= 0x202a && r <= 0x202e || r >= 0x2066 && r <= 0x2069
}

// printTerminalJSON is printJSON, made safe for a terminal.
func (a *app) printTerminalJSON(v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	_, err = a.out().Write(append(terminalSafeJSON(b), '\n'))
	return err
}

// plain is text a workload wrote, safe for a terminal: control characters
// and those that reorder text drawn as "?".
func plain(s string) string {
	return strings.Map(func(r rune) rune {
		if r == utf8.RuneError || unsafeRune(r) {
			return '?'
		}
		return r
	}, s)
}

// clip cuts s to n characters, an ellipsis ending one it cut.
func clip(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	r := []rune(s)
	return string(r[:n-1]) + "…"
}

// pad fills s with spaces to n characters.
func pad(s string, n int) string {
	return s + strings.Repeat(" ", max(0, n-utf8.RuneCountInString(s)))
}

// millis is a duration in milliseconds as a person reads it.
func millis(ms float64) string {
	switch {
	case ms >= 1000:
		return strconv.FormatFloat(ms/1000, 'f', 2, 64) + " s"
	case ms >= 10:
		return strconv.FormatFloat(ms, 'f', 0, 64) + " ms"
	}
	return strconv.FormatFloat(ms, 'f', 1, 64) + " ms"
}

// shortTime is an RFC 3339 time to the second, in UTC.
func shortTime(s string) string {
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		return plain(s)
	}
	return t.UTC().Format("2006-01-02T15:04:05Z")
}

// tracing shows the environment's tracing, or changes it.
func (a *app) tracing(args []string) error {
	fs := a.flags("tracing")
	on := fs.Bool("on", false, "keep the workloads' traces (from each one's next start)")
	off := fs.Bool("off", false, "keep none (running workloads' spans stop at once)")
	sample := fs.Float64("sample", -1, "the share of traces kept, 0 to 1 (from each workload's next start)")
	export := fs.String("export", "", "send every span kept to this collector's OTLP/HTTP endpoint (https)")
	var headers multi
	fs.Var(&headers, "header", "a header the export sends, NAME=SECRET: the value of an environment secret cloaked to the collector (repeatable)")
	noExport := fs.Bool("no-export", false, "send spans to no collector")
	previews := fs.String("previews", "", "on or off: trace pull requests' previews too (off until turned on)")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 0 {
		return usagef("tracing takes flags only: --on, --off, --sample RATIO, --export URL [--header NAME=SECRET]..., --no-export, --previews on|off")
	}
	if *on && *off {
		return usagef("--on and --off: give one")
	}
	set := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { set[f.Name] = true })
	if set["sample"] && (math.IsNaN(*sample) || *sample < 0 || *sample > 1) {
		return usagef("--sample takes a ratio from 0 to 1")
	}
	if set["export"] && *noExport {
		return usagef("--export and --no-export: give one")
	}
	if len(headers) > 0 && !set["export"] {
		return usagef("--header goes with --export")
	}
	if set["export"] && *export == "" {
		return usagef("--export takes the collector's https URL")
	}
	ch := compute.TracingChange{}
	switch {
	case *on:
		ch.Enabled = compute.Ptr(true)
	case *off:
		ch.Enabled = compute.Ptr(false)
	}
	if set["sample"] {
		ch.SampleRatio = sample
	}
	switch *previews {
	case "":
	case "on", "off":
		ch.Previews = compute.Ptr(*previews == "on")
	default:
		return usagef("--previews takes on or off")
	}
	if set["export"] {
		ex := &compute.TraceExportChange{Endpoint: *export}
		for _, h := range headers {
			name, secret, ok := strings.Cut(h, "=")
			if !ok || name == "" || secret == "" {
				return usagef("--header takes NAME=SECRET: the header, and the environment secret its value is")
			}
			ex.Headers = append(ex.Headers, compute.TraceExportHeader{Name: name, Secret: secret})
		}
		ch.Export = ex
	}
	c, _, err := a.client()
	if err != nil {
		return err
	}
	var t *compute.Tracing
	switch {
	case *noExport:
		t, err = c.SetTracingWithoutExport(a.ctx, ch)
	case ch.Enabled != nil || ch.SampleRatio != nil || ch.Export != nil || ch.Previews != nil:
		t, err = c.SetTracing(a.ctx, ch)
	default:
		t, err = c.GetTracing(a.ctx)
	}
	if err != nil {
		return err
	}
	if a.json {
		return a.printJSON(t)
	}
	w := a.out()
	switch t.State.Status {
	case "off":
		fmt.Fprintf(w, "tracing: off (sample ratio %s when on)\n", ratio(t.SampleRatio))
	case "paused":
		fmt.Fprintf(w, "tracing: paused, today's trace units are spent; spans are kept again from %s\n", shortTime(t.State.ResetsAt))
	default:
		fmt.Fprintf(w, "tracing: on, sample ratio %s\n", ratio(t.SampleRatio))
		// 0 while on is a server too old to say (a ratio of 0 is as asked).
		if e := t.State.EffectiveSampleRatio; e > 0 && e < t.SampleRatio {
			fmt.Fprintf(w, "requests traced now: a ratio of %.3g, lowered so today's trace units last the day\n", e)
		}
	}
	if t.State.UnitsLimit != nil {
		fmt.Fprintf(w, "today: %d trace units kept of %d a day (resets %s)\n", t.State.UnitsKept, *t.State.UnitsLimit, shortTime(t.State.ResetsAt))
	} else {
		fmt.Fprintf(w, "today: %d trace units kept\n", t.State.UnitsKept)
	}
	if t.Previews {
		fmt.Fprintln(w, "pull requests' previews: traced")
	}
	if n := t.State.AwaitingRestart; n > 0 && t.Enabled {
		fmt.Fprintf(w, "%d running instance(s) started while tracing was off: their spans are kept from their next start (a restart or a deploy)\n", n)
	}
	if ex := t.Export; ex != nil {
		exportLines(w, ex)
	}
	return nil
}

// exportLines says where the spans are exported, and how that goes.
func exportLines(w io.Writer, ex *compute.TraceExport) {
	var from []string
	for _, h := range ex.Headers {
		from = append(from, plain(h.Name)+" from "+plain(h.Secret))
	}
	line := "export: " + plain(ex.Endpoint)
	if len(from) > 0 {
		line += " (" + strings.Join(from, ", ") + ")"
	}
	fmt.Fprintln(w, line)
	st := ex.State
	failure := ""
	if f := st.LastFailure; f != nil {
		failure = exportFailure(f.Reason, f.Status) + " at " + shortTime(f.At)
	}
	switch st.Status {
	case "retrying":
		at := ""
		if st.RetryAt != nil {
			at = " from " + shortTime(*st.RetryAt)
		}
		fmt.Fprintf(w, "  retrying%s: %s\n", at, failure)
	case "stopped":
		fmt.Fprintf(w, "  stopped: %s; once that is put right, set the export again (impulse-compute tracing --export URL ...)\n", failure)
	default:
		if st.LastDeliveredAt != nil {
			fmt.Fprintf(w, "  delivering; last delivered %s\n", shortTime(*st.LastDeliveredAt))
		} else {
			fmt.Fprintln(w, "  delivering; nothing delivered yet")
		}
	}
	fmt.Fprintf(w, "  today: %d spans delivered", st.DeliveredToday.Spans)
	if d := st.DroppedToday.Spans; d > 0 {
		fmt.Fprintf(w, ", %d not sent (an hour late, or too large for the collector)", d)
	}
	fmt.Fprintln(w)
}

// exportFailure says what an export's failure was.
func exportFailure(reason string, status *int64) string {
	switch reason {
	case "http":
		if status != nil {
			return fmt.Sprintf("the collector answered %d", *status)
		}
		return "the collector answered with no valid HTTP status"
	case "timeout":
		return "the collector did not answer in time"
	case "unreachable":
		return "no connection to the collector on the public internet"
	case "tls":
		return "the collector's certificate is not trusted for its name"
	case "secret":
		return "a header's secret is gone, no longer cloaked to the collector, or no longer opens"
	}
	return plain(reason)
}

func ratio(r float64) string { return strconv.FormatFloat(r, 'f', -1, 64) }
