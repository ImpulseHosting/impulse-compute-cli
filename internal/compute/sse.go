package compute

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"strings"
)

// Event is a server-sent event: its type (log, end, stdout and so on;
// message when the stream names none), its ID when it has one, and its data.
type Event struct {
	ID   string
	Name string
	Data []byte
}

// maxEvent bounds one event's size: a stream that sends more is refused.
const maxEvent = 4 << 20

// ErrEventTooLarge is an event larger than maxEvent.
var ErrEventTooLarge = errors.New("compute: an event larger than 4 MiB")

// EventReader reads server-sent events: comments (keep-alives) skipped, data
// lines joined, the last ID kept.
type EventReader struct {
	br     *bufio.Reader
	LastID string // the last event ID the stream gave
}

// NewEventReader reads events from r.
func NewEventReader(r io.Reader) *EventReader { return &EventReader{br: bufio.NewReader(r)} }

// Next is the next event; io.EOF when the stream ended between events.
func (er *EventReader) Next() (Event, error) {
	var ev Event
	var data bytes.Buffer
	has := false
	size := 0
	for {
		line, err := er.br.ReadString('\n')
		size += len(line)
		if size > maxEvent {
			return Event{}, ErrEventTooLarge
		}
		if err != nil && (err != io.EOF || line == "") {
			if err == io.EOF && has {
				return Event{}, io.ErrUnexpectedEOF
			}
			return Event{}, err
		}
		line = strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r")
		if line == "" {
			if has {
				if ev.Name == "" {
					ev.Name = "message"
				}
				ev.Data = bytes.TrimSuffix(data.Bytes(), []byte("\n"))
				if ev.ID != "" {
					er.LastID = ev.ID
				}
				return ev, nil
			}
			if err == io.EOF {
				return Event{}, io.EOF
			}
			continue
		}
		if strings.HasPrefix(line, ":") {
			continue // a comment: a keep-alive
		}
		field, value, _ := strings.Cut(line, ":")
		value = strings.TrimPrefix(value, " ")
		switch field {
		case "event":
			ev.Name, has = value, true
		case "data":
			data.WriteString(value)
			data.WriteByte('\n')
			has = true
		case "id":
			// Kept with the event, and the reader's last ID only once the
			// event is whole: a resume never passes an event it lost.
			if !strings.ContainsRune(value, 0) {
				ev.ID = value
			}
		}
		if err == io.EOF {
			return Event{}, io.ErrUnexpectedEOF
		}
	}
}
