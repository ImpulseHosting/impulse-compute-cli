package app

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/ImpulseHosting/impulse-compute-cli/internal/compute"
)

// logLine is one line of a log stream.
type logLine struct {
	TS       string `json:"ts"`
	Stream   string `json:"stream"`
	Line     string `json:"line"`
	Instance string `json:"instance"`
}

// followLogs reads a log stream of server-sent events, resuming after a
// dropped connection from the last ID it was given, until the stream's end
// event (a build's or a run's: answered as its outcome) or the context's
// end. open opens the stream from lastID ("" at first).
func followLogs(ctx context.Context, open func(lastID string) (*http.Response, error), line func(logLine)) (string, error) {
	lastID := ""
	quiet := 0
	for {
		resp, err := open(lastID)
		if err != nil {
			return "", err
		}
		er := compute.NewEventReader(resp.Body)
		got := false
		for {
			ev, err := er.Next()
			if err != nil {
				break
			}
			got = true
			switch ev.Name {
			case "log":
				var l logLine
				if json.Unmarshal(ev.Data, &l) == nil {
					line(l)
				}
			case "end":
				resp.Body.Close()
				var e struct {
					Outcome string `json:"outcome"`
				}
				json.Unmarshal(ev.Data, &e)
				return e.Outcome, nil
			}
		}
		resp.Body.Close()
		if er.LastID != "" {
			lastID = er.LastID
		}
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		// The stream ended without its end (an hour passed, or the
		// connection dropped): resume, waiting a little when it gave nothing.
		if got {
			quiet = 0
		} else {
			quiet++
		}
		if err := pause(ctx, time.Duration(min(quiet, 5))*time.Second); err != nil {
			return "", err
		}
	}
}

func pause(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

func (a *app) logs(args []string) error {
	fs := a.flags("logs")
	follow := fs.Bool("follow", false, "stream new lines as they come")
	since := fs.String("since", "", "lines at or after this time (RFC 3339)")
	grep := fs.String("grep", "", "lines holding this text")
	limit := fs.Int64("limit", 200, "lines in one page, the oldest kept first (without --follow or --tail)")
	tail := fs.Int("tail", 0, "the last N lines, at most 5000 (a service's of the last hour unless --since says)")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 1 {
		return usagef("logs takes a service's name or ID, or a job run's ID")
	}
	if *tail < 0 || *tail > 5000 || (*tail > 0 && *follow) {
		return usagef("--tail takes 1 to 5000 lines, without --follow")
	}
	c, _, err := a.client()
	if err != nil {
		return err
	}
	if *tail > 0 {
		lines, complete, err := tailLogs(a.ctx, c, pos[0], *tail, *since, *grep)
		if err != nil {
			return err
		}
		if a.json {
			if lines == nil {
				lines = []logLine{}
			}
			return a.printJSON(map[string]any{"items": lines, "complete": complete})
		}
		for _, l := range lines {
			a.printLine(l)
		}
		if !complete {
			a.say("(the logs go on past what was read: these are not the last lines; narrow them with --since)")
		}
		return nil
	}
	p := &compute.StreamLogsParams{Workload: compute.Ptr(pos[0])}
	if *since != "" {
		p.Since = since
	}
	if *grep != "" {
		p.Q = grep
	}
	if !*follow {
		p.Limit = limit
		resp, err := c.StreamLogs(a.ctx, p)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		var page struct {
			Items      []logLine `json:"items"`
			NextCursor *string   `json:"next_cursor"`
		}
		if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<20)).Decode(&page); err != nil {
			return fmt.Errorf("the logs: %w", err)
		}
		if a.json {
			return a.printJSON(page)
		}
		for _, l := range page.Items {
			a.printLine(l)
		}
		return nil
	}
	p.Follow = compute.Ptr(true)
	outcome, err := followLogs(a.ctx, func(lastID string) (*http.Response, error) {
		q := *p
		if lastID != "" {
			q.LastEventID, q.Since = compute.Ptr(lastID), nil
		}
		return c.StreamLogs(a.ctx, &q)
	}, a.printLine)
	if a.ctx.Err() != nil {
		return exitWith(exitInterrupted, "stopped following")
	}
	if err != nil {
		return err
	}
	if a.json {
		a.event("done", map[string]any{"outcome": outcome})
	} else {
		a.say("(ended: %s)", outcome)
	}
	return nil
}

// printLine writes a log line: as a JSON Lines event, or as its time and
// text.
func (a *app) printLine(l logLine) {
	if a.json {
		a.event("log", map[string]any{"ts": l.TS, "stream": l.Stream, "line": l.Line, "instance": l.Instance})
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	fmt.Fprintf(a.env.Stdout, "%s %s\n", l.TS, l.Line)
}
