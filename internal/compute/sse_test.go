package compute

import (
	"errors"
	"io"
	"strings"
	"testing"
)

// Events as the API writes them: lines with an ID on a batch's last,
// keep-alives, an end without an ID; data lines joined; CRLF taken.
func TestEventReader(t *testing.T) {
	stream := ": keep-alive\n\n" +
		"event: log\ndata: {\"line\":\"one\"}\n\n" +
		"id: pos-2\nevent: log\ndata: {\"line\":\"two\"}\n\n" +
		"event: stdout\r\ndata: a\r\ndata: b\r\n\r\n" +
		"data: no name\n\n" +
		"event: end\ndata: {\"outcome\":\"succeeded\"}\n\n"
	er := NewEventReader(strings.NewReader(stream))
	want := []Event{{Name: "log", Data: []byte(`{"line":"one"}`)}, {ID: "pos-2", Name: "log", Data: []byte(`{"line":"two"}`)},
		{Name: "stdout", Data: []byte("a\nb")}, {Name: "message", Data: []byte("no name")}, {Name: "end", Data: []byte(`{"outcome":"succeeded"}`)}}
	for i, w := range want {
		ev, err := er.Next()
		if err != nil || ev.ID != w.ID || ev.Name != w.Name || string(ev.Data) != string(w.Data) {
			t.Fatalf("event %d: %+v %v, want %+v", i, ev, err, w)
		}
	}
	if _, err := er.Next(); err != io.EOF || er.LastID != "pos-2" {
		t.Fatalf("the end: %v, last ID %q", err, er.LastID)
	}
	// A stream cut inside an event is not a clean end: inside a line, or
	// after its lines but before the blank line that ends it.
	for _, cut := range []string{"event: log\ndata: {\"line\":\"cut", "event: log\ndata: {\"line\":\"whole\"}\n"} {
		er = NewEventReader(strings.NewReader(cut))
		if _, err := er.Next(); !errors.Is(err, io.ErrUnexpectedEOF) {
			t.Fatalf("a cut event %q: %v", cut, err)
		}
	}
	// An event past the bound is refused.
	er = NewEventReader(strings.NewReader("data: " + strings.Repeat("x", maxEvent) + "\n\n"))
	if _, err := er.Next(); !errors.Is(err, ErrEventTooLarge) {
		t.Fatalf("a huge event: %v", err)
	}
}
