package compute

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
)

// Error is the API's answer that a call failed: its problem's fields.
type Error struct {
	Status        int
	Code          string // the problem's code, or unexpected_response for an answer that is not the API's
	Title         string
	Detail        string
	RequestID     string
	Retryable     bool
	RetryAfter    *int64 // seconds
	ResourceID    string
	OperationID   string
	Limit         *ErrorLimit
	InvalidParams []InvalidParam
	Attempts      int

	marked *bool // the problem's own retryable, when it said
}

// ErrorLimit is the limit a call ran into.
type ErrorLimit struct {
	Name  string  `json:"name"`
	Value float64 `json:"value"`
}

// InvalidParam is a parameter the API refused, and why.
type InvalidParam struct {
	Name     string `json:"name"`
	Code     string `json:"code"` // missing, malformed, unsupported, conflicting, stale, out_of_policy
	Guidance string `json:"guidance"`
}

func (e *Error) Error() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s (%d)", e.Code, e.Status)
	switch {
	case e.Detail != "":
		b.WriteString(": " + e.Detail)
	case e.Title != "":
		b.WriteString(": " + e.Title)
	}
	for _, p := range e.InvalidParams {
		fmt.Fprintf(&b, "; %s %s", p.Name, p.Code)
		if p.Guidance != "" {
			b.WriteString(": " + p.Guidance)
		}
	}
	if e.RequestID != "" {
		b.WriteString(" [request " + e.RequestID + "]")
	}
	return b.String()
}

// ConnectionError is a call that got no answer: refused, reset, timed out,
// or cut before its answer was read. It does not unwrap to its cause: a
// timeout of the call's own is no cancellation of the caller's, and a
// network timeout no deadline of the caller's (Err holds the cause).
type ConnectionError struct {
	Operation string
	RequestID string
	Attempts  int
	TimedOut  bool
	Err       error
}

func (e *ConnectionError) Error() string {
	if e.TimedOut {
		return fmt.Sprintf("%s: no answer in time (%d attempts) [request %s]", e.Operation, e.Attempts, e.RequestID)
	}
	return fmt.Sprintf("%s: %s (%d attempts) [request %s]", e.Operation, cause(e.Err), e.Attempts, e.RequestID)
}

// cause is a transport error's text without its URL's query, which may hold
// a signature (an upload's URL is a credential while it lives).
func cause(err error) string {
	var ue *url.Error
	if errors.As(err, &ue) {
		u := ue.URL
		if p, perr := url.Parse(u); perr == nil {
			p.RawQuery, p.Fragment, p.User = "", "", nil
			u = p.String()
		} else if i := strings.IndexAny(u, "?#"); i >= 0 {
			u = u[:i]
		}
		return fmt.Sprintf("%s %s: %v", ue.Op, u, ue.Err)
	}
	if err == nil {
		return "no answer"
	}
	return err.Error()
}

// problem is a problem answer as the API writes it.
type problem struct {
	Title         string         `json:"title"`
	Status        int            `json:"status"`
	Code          string         `json:"code"`
	Detail        string         `json:"detail"`
	RequestID     string         `json:"request_id"`
	Retryable     *bool          `json:"retryable"`
	RetryAfter    *int64         `json:"retry_after"`
	ResourceID    string         `json:"resource_id"`
	OperationID   string         `json:"operation_id"`
	Limit         *ErrorLimit    `json:"limit"`
	InvalidParams []InvalidParam `json:"invalid_params"`
}

var jsonType = regexp.MustCompile(`(?i)json`)

// errorOf is an error answer as an Error: its problem, or an unexpected
// answer when it holds none.
func errorOf(resp *http.Response, requestID string, attempts int, body []byte) *Error {
	if jsonType.MatchString(resp.Header.Get("Content-Type")) {
		var p problem
		if json.Unmarshal(body, &p) == nil && p.Code != "" && p.Title != "" {
			id := p.RequestID
			if id == "" {
				id = firstNonEmpty(resp.Header.Get("X-Request-Id"), requestID)
			}
			e := &Error{Status: resp.StatusCode, Code: p.Code, Title: p.Title, Detail: p.Detail, RequestID: id,
				RetryAfter: p.RetryAfter, ResourceID: p.ResourceID, OperationID: p.OperationID, Limit: p.Limit,
				InvalidParams: p.InvalidParams, Attempts: attempts, marked: p.Retryable}
			e.Retryable = p.Retryable != nil && *p.Retryable
			return e
		}
	}
	return unexpected(resp, firstNonEmpty(resp.Header.Get("X-Request-Id"), requestID), attempts, body)
}

// unexpected is an answer that is not the API's (a proxy's page, a body that
// does not parse).
func unexpected(resp *http.Response, requestID string, attempts int, body []byte) *Error {
	snippet := strings.Join(strings.Fields(string(body)), " ")
	if len(snippet) > 200 {
		snippet = snippet[:200]
	}
	e := &Error{Status: resp.StatusCode, Code: "unexpected_response", Title: fmt.Sprintf("an answer that is not the API's (%s)", resp.Status),
		RequestID: requestID, Retryable: retryStatuses[resp.StatusCode], Attempts: attempts}
	if snippet != "" {
		e.Detail = fmt.Sprintf("an answer that is not the API's (%d): %s", resp.StatusCode, snippet)
	}
	return e
}

func firstNonEmpty(s ...string) string {
	for _, v := range s {
		if v != "" {
			return v
		}
	}
	return ""
}
