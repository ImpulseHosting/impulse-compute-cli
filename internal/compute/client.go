// Package compute is the Compute API's Go client: one method per operation
// (generated.go, from the API's OpenAPI document) and the runtime they call,
// which follows the SDKs' rules: authentication, request IDs, idempotency
// keys kept across retries, retries of what may be retried, and problems as
// errors.
package compute

import (
	"bytes"
	"context"
	crand "crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// DefaultBaseURL is the Compute API's public address.
const DefaultBaseURL = "https://api.impulse.host/compute/v1"

// Version is the client's version, set when a release is built.
var Version = "dev"

const (
	defaultTimeout = 60 * time.Second
	defaultRetries = 2
	maxRetryAfter  = time.Minute
	maxErrorBody   = 1 << 20
)

// retryStatuses are answers retried unless the problem says otherwise.
var retryStatuses = map[int]bool{429: true, 502: true, 503: true, 504: true}

// Client calls the Compute API with one environment's key.
type Client struct {
	baseURL    string
	apiKey     string
	hc         *http.Client
	timeout    time.Duration
	maxRetries int
	agent      string
	headers    map[string]string
}

// Option configures a Client.
type Option func(*Client)

// WithAPIKey sets the key (COMPUTE_API_KEY otherwise).
func WithAPIKey(key string) Option { return func(c *Client) { c.apiKey = key } }

// WithBaseURL sets the API's base URL (COMPUTE_API_URL otherwise, else the
// public API).
func WithBaseURL(u string) Option { return func(c *Client) { c.baseURL = u } }

// WithHTTPClient sets the HTTP client. Its redirect policy is its own: the
// client's default follows none, so the key goes nowhere but the API.
func WithHTTPClient(h *http.Client) Option { return func(c *Client) { c.hc = h } }

// WithTimeout sets how long a call waits for its answer (60 s otherwise; 0
// waits as long as it takes). A stream's or a file's call waits so long for
// its first bytes.
func WithTimeout(d time.Duration) Option { return func(c *Client) { c.timeout = d } }

// WithMaxRetries sets how many times a call that failed for a passing reason
// is tried again (2 otherwise).
func WithMaxRetries(n int) Option { return func(c *Client) { c.maxRetries = n } }

// WithUserAgent names the program calling, ahead of the client's own name.
func WithUserAgent(product string) Option {
	return func(c *Client) { c.agent = strings.TrimSpace(product + " " + c.agent) }
}

// WithHeader sends a header with every call.
func WithHeader(name, value string) Option {
	return func(c *Client) {
		if c.headers == nil {
			c.headers = map[string]string{}
		}
		c.headers[name] = value
	}
}

// New makes a client. The key and the base URL come from its options, else
// from COMPUTE_API_KEY and COMPUTE_API_URL. The base URL must be https,
// except to a loopback address.
func New(opts ...Option) (*Client, error) {
	c := &Client{apiKey: os.Getenv("COMPUTE_API_KEY"), baseURL: os.Getenv("COMPUTE_API_URL"), timeout: defaultTimeout,
		maxRetries: defaultRetries, agent: "impulse-compute-go/" + Version}
	for _, o := range opts {
		o(c)
	}
	if c.baseURL == "" {
		c.baseURL = DefaultBaseURL
	}
	c.baseURL = strings.TrimRight(c.baseURL, "/")
	if c.apiKey == "" {
		return nil, errors.New("compute: no API key: pass one, or set COMPUTE_API_KEY")
	}
	if err := CheckBaseURL(c.baseURL); err != nil {
		return nil, err
	}
	if c.hc == nil {
		c.hc = &http.Client{CheckRedirect: noRedirects}
	}
	if c.maxRetries < 0 {
		c.maxRetries = 0
	}
	return c, nil
}

// BaseURL is the API's base URL the client calls.
func (c *Client) BaseURL() string { return c.baseURL }

// CheckBaseURL refuses a base URL a key must not be sent to: one that is not
// https, unless its host is a loopback address.
func CheckBaseURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return fmt.Errorf("compute: the API's URL %q is not a URL", raw)
	}
	switch u.Scheme {
	case "https":
		return nil
	case "http":
		host := u.Hostname()
		if ip := net.ParseIP(host); host == "localhost" || (ip != nil && ip.IsLoopback()) {
			return nil
		}
		return fmt.Errorf("compute: the API's URL %q is plain http: a key is sent only over https (or to this machine)", raw)
	}
	return fmt.Errorf("compute: the API's URL %q is not https", raw)
}

func noRedirects(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

// CallOption configures one call.
type CallOption func(*callOptions)

type callOptions struct {
	idempotencyKey string
	headers        map[string]string
	timeout        *time.Duration
	maxRetries     *int
}

// WithIdempotencyKey sets the Idempotency-Key of a call that changes
// something: the same key applies the change once. A fresh one is made for
// each call otherwise, and kept across that call's retries.
func WithIdempotencyKey(key string) CallOption {
	return func(o *callOptions) { o.idempotencyKey = key }
}

// WithCallHeader sends a header with this call.
func WithCallHeader(name, value string) CallOption {
	return func(o *callOptions) {
		if o.headers == nil {
			o.headers = map[string]string{}
		}
		o.headers[name] = value
	}
}

// WithCallTimeout sets how long this call waits for its answer (0 waits as
// long as it takes).
func WithCallTimeout(d time.Duration) CallOption { return func(o *callOptions) { o.timeout = &d } }

// WithCallRetries sets this call's retries, in place of the client's.
func WithCallRetries(n int) CallOption { return func(o *callOptions) { o.maxRetries = &n } }

// resultKind is what a call's answer is.
type resultKind int

const (
	resultJSON      resultKind = iota // a JSON object, parsed
	resultEmpty                       // nothing
	resultRaw                         // the response itself, to read: a file, an event stream
	resultOperation                   // an operation, parsed
)

// callSpec is one operation's call, as the generated methods describe it.
type callSpec struct {
	operation, method, path string
	query                   url.Values
	headers                 map[string]string
	body                    any       // sent as JSON when not nil
	binary                  io.Reader // sent as bytes when not nil
	mutation                bool
	result                  resultKind
}

// optional is an optional body: nil when the pointer is.
func optional[T any](p *T) any {
	if p == nil {
		return nil
	}
	return p
}

// Ptr is a pointer to v: for the optional fields of requests.
func Ptr[T any](v T) *T { return &v }

// call makes a call and parses its answer into out (nil for none).
func (c *Client) call(ctx context.Context, s callSpec, out any, opts []CallOption) error {
	resp, body, err := c.do(ctx, s, opts)
	if err != nil {
		return err
	}
	if s.result == resultEmpty || out == nil {
		return nil
	}
	if err := json.Unmarshal(body, out); err != nil {
		return unexpected(resp, resp.Header.Get("X-Request-Id"), 1, body)
	}
	return nil
}

// callRaw makes a call whose answer the caller reads, and closes.
func (c *Client) callRaw(ctx context.Context, s callSpec, opts []CallOption) (*http.Response, error) {
	resp, _, err := c.do(ctx, s, opts)
	return resp, err
}

// do makes a call, retrying what may be retried: a call with no answer, an
// answer cut short, and the answers the API marks retryable (else 429, 502,
// 503 and 504). It answers the response and, unless the result is raw, its
// body read in full.
func (c *Client) do(ctx context.Context, s callSpec, opts []CallOption) (*http.Response, []byte, error) {
	var o callOptions
	for _, f := range opts {
		f(&o)
	}
	target := c.baseURL + s.path
	if len(s.query) > 0 {
		target += "?" + s.query.Encode()
	}
	requestID := NewUUID()
	idem := o.idempotencyKey
	if s.mutation && idem == "" {
		idem = NewUUID()
	}
	var payload []byte
	if s.body != nil {
		b, err := json.Marshal(s.body)
		if err != nil {
			return nil, nil, fmt.Errorf("compute: %s: the request: %w", s.operation, err)
		}
		payload = b
	}
	// A body read from a stream is sent once: it is retried only when it can
	// be read again from its start.
	var seeker io.Seeker
	start, length := int64(0), int64(-1)
	once := false
	if s.binary != nil {
		if sk, ok := s.binary.(io.Seeker); ok {
			pos, err := sk.Seek(0, io.SeekCurrent)
			if err != nil {
				return nil, nil, fmt.Errorf("compute: %s: the body: %w", s.operation, err)
			}
			end, err := sk.Seek(0, io.SeekEnd)
			if err != nil {
				return nil, nil, fmt.Errorf("compute: %s: the body: %w", s.operation, err)
			}
			if _, err := sk.Seek(pos, io.SeekStart); err != nil {
				return nil, nil, fmt.Errorf("compute: %s: the body: %w", s.operation, err)
			}
			seeker, start, length = sk, pos, end-pos
		} else {
			once = true
		}
	}
	retries := c.maxRetries
	if o.maxRetries != nil {
		retries = max(0, *o.maxRetries)
	}
	if once {
		retries = 0
	}
	timeout := c.timeout
	if o.timeout != nil {
		timeout = *o.timeout
	}
	for attempt := 1; ; attempt++ {
		var body io.Reader
		var sent chan struct{}
		switch {
		case payload != nil:
			body = bytes.NewReader(payload)
		case s.binary != nil:
			if seeker != nil && attempt > 1 {
				if _, err := seeker.Seek(start, io.SeekStart); err != nil {
					return nil, nil, fmt.Errorf("compute: %s: the body: %w", s.operation, err)
				}
			}
			// Not a Closer: the transport must not close the caller's file
			// (a retry reads it again). Its sending is not timed: an upload
			// takes as long as it takes, and the wait for its answer is.
			sent = make(chan struct{})
			body = &sentReader{r: s.binary, sent: sent}
		}
		actx, cancel := context.WithCancel(ctx)
		timer := &attemptTimer{}
		if timeout > 0 {
			if sent == nil {
				timer.start(timeout, cancel)
			} else {
				go func() {
					select {
					case <-sent:
						timer.start(timeout, cancel)
					case <-actx.Done():
					}
				}()
			}
		}
		req, err := http.NewRequestWithContext(actx, s.method, target, body)
		if err != nil {
			cancel()
			return nil, nil, fmt.Errorf("compute: %s: %w", s.operation, err)
		}
		if length >= 0 {
			req.ContentLength = length
		}
		for k, v := range c.headers {
			req.Header.Set(k, v)
		}
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
		req.Header.Set("X-Request-Id", requestID)
		req.Header.Set("User-Agent", c.agent)
		if s.result != resultRaw {
			req.Header.Set("Accept", "application/json")
		}
		if s.mutation {
			req.Header.Set("Idempotency-Key", idem)
		}
		switch {
		case payload != nil:
			req.Header.Set("Content-Type", "application/json")
		case s.binary != nil:
			req.Header.Set("Content-Type", "application/octet-stream")
		}
		for k, v := range s.headers {
			req.Header.Set(k, v)
		}
		for k, v := range o.headers {
			req.Header.Set(k, v)
		}
		resp, err := c.hc.Do(req)
		if err != nil {
			timer.stop()
			cancel()
			if ctx.Err() != nil {
				return nil, nil, ctx.Err()
			}
			failure := &ConnectionError{Operation: s.operation, RequestID: requestID, Attempts: attempt, TimedOut: timer.fired.Load(), Err: err}
			if attempt > retries {
				return nil, nil, failure
			}
			if err := sleep(ctx, backoff(attempt)); err != nil {
				return nil, nil, err
			}
			continue
		}
		if resp.StatusCode/100 == 2 && s.result == resultRaw {
			// The caller reads the body for as long as it takes, unless it
			// stays quiet past streamIdle (the API sends a keep-alive well
			// within it); closing it ends this attempt's context.
			timer.stop()
			resp.Body = &closer{ReadCloser: newIdleBody(resp.Body, streamIdle, cancel), done: cancel}
			return resp, nil, nil
		}
		if resp.StatusCode/100 == 2 {
			data, err := io.ReadAll(resp.Body)
			resp.Body.Close()
			timer.stop()
			cancel()
			if err != nil {
				if ctx.Err() != nil {
					return nil, nil, ctx.Err()
				}
				// The answer was cut: the call is safe to make again (a
				// change, by its idempotency key).
				failure := &ConnectionError{Operation: s.operation, RequestID: requestID, Attempts: attempt, TimedOut: timer.fired.Load(), Err: err}
				if attempt > retries {
					return nil, nil, failure
				}
				if err := sleep(ctx, backoff(attempt)); err != nil {
					return nil, nil, err
				}
				continue
			}
			return resp, data, nil
		}
		data, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBody))
		resp.Body.Close()
		timer.stop()
		cancel()
		e := errorOf(resp, requestID, attempt, data)
		wait, again := retryWait(resp, e, attempt)
		if attempt > retries || !again {
			return nil, nil, e
		}
		if err := sleep(ctx, wait); err != nil {
			return nil, nil, err
		}
	}
}

// streamIdle bounds a stream's quiet once it has begun (tests shorten it).
var streamIdle = 90 * time.Second

// attemptTimer bounds one attempt: started at once, or once its body is
// sent; stopped when the answer is in.
type attemptTimer struct {
	mu      sync.Mutex
	t       *time.Timer
	stopped bool
	fired   atomic.Bool
}

func (a *attemptTimer) start(d time.Duration, cancel func()) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.stopped {
		return
	}
	a.t = time.AfterFunc(d, func() { a.fired.Store(true); cancel() })
}

func (a *attemptTimer) stop() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.stopped = true
	if a.t != nil {
		a.t.Stop()
	}
}

// sentReader tells when its body has been read to its end: sent.
type sentReader struct {
	r    io.Reader
	sent chan struct{}
	once sync.Once
}

func (s *sentReader) Read(p []byte) (int, error) {
	n, err := s.r.Read(p)
	if err != nil {
		s.once.Do(func() { close(s.sent) })
	}
	return n, err
}

// idleBody ends a stream that stays quiet past d (by cancelling its
// attempt), so a reader resumes it instead of waiting for ever.
type idleBody struct {
	io.ReadCloser
	t *time.Timer
	d time.Duration
}

func newIdleBody(rc io.ReadCloser, d time.Duration, cancel func()) io.ReadCloser {
	return &idleBody{ReadCloser: rc, t: time.AfterFunc(d, cancel), d: d}
}

func (b *idleBody) Read(p []byte) (int, error) {
	n, err := b.ReadCloser.Read(p)
	if n > 0 {
		b.t.Reset(b.d)
	}
	return n, err
}

func (b *idleBody) Close() error {
	b.t.Stop()
	return b.ReadCloser.Close()
}

// closer ends a raw answer's context when its body is closed.
type closer struct {
	io.ReadCloser
	done func()
}

func (c *closer) Close() error {
	err := c.ReadCloser.Close()
	c.done()
	return err
}

// retryWait is how long to wait before retrying an error answer, and
// whether it is retried at all.
func retryWait(resp *http.Response, e *Error, attempt int) (time.Duration, bool) {
	if e.marked != nil && !*e.marked {
		return 0, false
	}
	if (e.marked == nil || !*e.marked) && !retryStatuses[resp.StatusCode] {
		return 0, false
	}
	after := time.Duration(-1)
	if h := strings.TrimSpace(resp.Header.Get("Retry-After")); h != "" {
		if n, err := strconv.ParseFloat(h, 64); err == nil && n >= 0 {
			after = time.Duration(n * float64(time.Second))
		} else if t, err := http.ParseTime(h); err == nil {
			after = max(0, time.Until(t))
		}
	}
	if after < 0 && e.RetryAfter != nil {
		after = time.Duration(*e.RetryAfter) * time.Second
	}
	if after < 0 {
		return backoff(attempt), true
	}
	// A wait past a minute is the caller's to make: the error says how long.
	return after, after <= maxRetryAfter
}

// backoffBase is the first retry's wait (tests shorten it).
var backoffBase = 500 * time.Millisecond

// backoff is the wait before attempt+1: from 0.5 s, doubling, to 8 s, with
// a quarter's jitter either way.
func backoff(attempt int) time.Duration {
	base := min(8*time.Second, backoffBase<<min(max(0, attempt-1), 5))
	return min(8*time.Second, time.Duration(float64(base)*(0.75+rand.Float64()*0.5)))
}

func sleep(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// NewUUID is a random (version 4) UUID.
func NewUUID() string {
	var b [16]byte
	if _, err := crand.Read(b[:]); err != nil {
		panic("compute: no randomness: " + err.Error())
	}
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
