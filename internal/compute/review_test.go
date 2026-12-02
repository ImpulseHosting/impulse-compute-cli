package compute

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// The review's findings (2026-11-11), each held to its fix.

// A resume never passes an event it lost: the last ID is an event's only
// once the event is whole.
func TestTheLastIDIsAWholeEvents(t *testing.T) {
	er := NewEventReader(strings.NewReader("id: 1\nevent: stdout\ndata: aGk=\n\nid: 2\nevent: stdout\ndata: bG9zdA=="))
	if ev, err := er.Next(); err != nil || ev.ID != "1" || er.LastID != "1" {
		t.Fatalf("the first: %+v %v %q", ev, err, er.LastID)
	}
	if _, err := er.Next(); !errors.Is(err, io.ErrUnexpectedEOF) || er.LastID != "1" {
		t.Fatalf("a cut event moved the last ID: %v %q", err, er.LastID)
	}
}

// A file's body is the caller's: a retry reads it again (the transport
// never closes it), and its sending is never cut by the call's timeout.
func TestAFileBodyIsRetriedAndNeverTimedWhileSent(t *testing.T) {
	var n atomic.Int32
	var got [][]byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		got = append(got, b)
		if n.Add(1) == 1 {
			w.WriteHeader(503)
			return
		}
		w.WriteHeader(204)
	}))
	defer srv.Close()
	p := filepath.Join(t.TempDir(), "f")
	os.WriteFile(p, []byte("hello"), 0o644)
	f, _ := os.Open(p)
	defer f.Close()
	if err := client(t, srv.URL).WriteFile(context.Background(), "sbx_1", &WriteFileParams{Path: Ptr("/tmp/f")}, f); err != nil ||
		len(got) != 2 || string(got[1]) != "hello" {
		t.Fatalf("a file retried: %v, bodies %q", err, got)
	}
	// An upload that takes longer than the call's timeout to send (its
	// first 2 MiB read slowly, over half a second, under a 300 ms timeout):
	// only the wait for its answer is timed. ("Sent" is handed to the
	// kernel, so its tail goes fast: a 16 MiB body outruns any socket
	// buffer.)
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		buf := make([]byte, 32<<10)
		read := 0
		for {
			if read < 2<<20 {
				time.Sleep(10 * time.Millisecond)
			}
			n, err := io.ReadFull(r.Body, buf)
			read += n
			if err != nil {
				break
			}
		}
		w.WriteHeader(204)
	}))
	defer slow.Close()
	body := bytes.NewReader(bytes.Repeat([]byte("x"), 16<<20))
	if err := client(t, slow.URL, WithTimeout(300*time.Millisecond), WithMaxRetries(0)).WriteFile(context.Background(), "sbx_1",
		&WriteFileParams{Path: Ptr("/tmp/f")}, body); err != nil {
		t.Fatalf("a slow upload: %v", err)
	}
}

// A PUT whose bytes are sent and that gets no answer ends; a stream that
// goes quiet past its bound ends (so its reader resumes it).
func TestWaitsHaveBounds(t *testing.T) {
	putAnswerWait, streamIdle = 300*time.Millisecond, 300*time.Millisecond
	defer func() { putAnswerWait, streamIdle = 2*time.Minute, 90*time.Second }()
	blobs := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body)
		<-r.Context().Done() // takes the bytes, never answers
	}))
	defer blobs.Close()
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(201)
		io.WriteString(w, `{"id":"upl_1","put_url":"`+blobs.URL+`/b?X-Amz-Signature=deadbeef","put_headers":{},"expires_at":"t"}`)
	}))
	defer api.Close()
	start := time.Now()
	_, err := client(t, api.URL, WithMaxRetries(0)).Upload(context.Background(), bytes.NewReader([]byte("abc")), 3, strings.Repeat("a", 64), "")
	var ce *ConnectionError
	if !errors.As(err, &ce) || !ce.TimedOut || strings.Contains(err.Error(), "deadbeef") || time.Since(start) > 30*time.Second {
		t.Fatalf("a PUT never answered: %v after %s", err, time.Since(start))
	}
	quiet := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(200)
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	defer quiet.Close()
	resp, err := client(t, quiet.URL).StreamLogs(context.Background(), &StreamLogsParams{Workload: Ptr("web"), Follow: Ptr(true)})
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	done := make(chan error, 1)
	go func() { _, err := io.ReadAll(resp.Body); done <- err }()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("a quiet stream ended cleanly")
		}
	case <-time.After(10 * time.Second):
		t.Fatal("a quiet stream never ended")
	}
}
