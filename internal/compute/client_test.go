package compute

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const testKey = "icompk_v1_AAAAAAAAAAAAAAAAAAAAAA_BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB"

func init() { backoffBase = time.Millisecond }

// seen is one request a test server took.
type seen struct {
	method, path, query, auth, requestID, idem, agent, contentType string
	body                                                           []byte
}

// server answers each request with the next of answers (the last again once
// they run out), recording what it took.
type server struct {
	*httptest.Server
	mu   sync.Mutex
	took []seen
}

type answer struct {
	status  int
	headers map[string]string
	body    string
}

func newServer(t *testing.T, answers ...answer) *server {
	t.Helper()
	s := &server{}
	n := 0
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		s.mu.Lock()
		s.took = append(s.took, seen{method: r.Method, path: r.URL.Path, query: r.URL.RawQuery, auth: r.Header.Get("Authorization"),
			requestID: r.Header.Get("X-Request-Id"), idem: r.Header.Get("Idempotency-Key"), agent: r.Header.Get("User-Agent"),
			contentType: r.Header.Get("Content-Type"), body: b})
		a := answers[min(n, len(answers)-1)]
		n++
		s.mu.Unlock()
		for k, v := range a.headers {
			w.Header().Set(k, v)
		}
		w.WriteHeader(a.status)
		io.WriteString(w, a.body)
	}))
	t.Cleanup(s.Close)
	return s
}

func (s *server) requests() []seen {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]seen(nil), s.took...)
}

func client(t *testing.T, base string, opts ...Option) *Client {
	t.Helper()
	c, err := New(append([]Option{WithAPIKey(testKey), WithBaseURL(base)}, opts...)...)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func problemAnswer(status int, code string, extra string) answer {
	return answer{status: status, headers: map[string]string{"Content-Type": "application/problem+json"},
		body: `{"type":"urn:impulse-compute:problem:` + code + `","title":"t","status":` + itoa(status) + `,"code":"` + code + `","request_id":"req_x"` + extra + `}`}
}

func itoa(n int) string { b, _ := json.Marshal(n); return string(b) }

const opJSON = `{"id":"op_01","kind":"deployment.create","state":"queued","terminal":false,"resource_id":"dpl_01","accepted_at":"2026-11-11T00:00:00Z","updated_at":"2026-11-11T00:00:00Z"}`

// A mutation's retries carry one Idempotency-Key and one request ID; the
// key, the agent and the JSON body go with every attempt.
func TestARetryKeepsItsIdempotencyKey(t *testing.T) {
	s := newServer(t, problemAnswer(503, "service_unavailable", `,"retryable":true`), answer{status: 502},
		answer{status: 202, headers: map[string]string{"Content-Type": "application/json"}, body: opJSON})
	c := client(t, s.URL, WithUserAgent("impulse-compute-cli/9.9.9"))
	op, err := c.CreateDeployment(context.Background(), "web", DeploymentCreate{Source: Source{Upload: Ptr("upl_01")}, Trigger: Ptr("cli")})
	if err != nil || op.ID != "op_01" || op.ResourceID == nil || *op.ResourceID != "dpl_01" {
		t.Fatalf("the deployment: %+v %v", op, err)
	}
	got := s.requests()
	if len(got) != 3 {
		t.Fatalf("%d attempts, want 3", len(got))
	}
	for _, r := range got {
		if r.idem == "" || r.idem != got[0].idem || r.requestID == "" || r.requestID != got[0].requestID || r.auth != "Bearer "+testKey ||
			r.agent != "impulse-compute-cli/9.9.9 impulse-compute-go/dev" || r.contentType != "application/json" ||
			string(r.body) != `{"source":{"upload":"upl_01"},"trigger":"cli"}` || r.path != "/services/web/deployments" || r.method != "POST" {
			t.Fatalf("an attempt: %+v", r)
		}
	}
	// A caller's key is the key sent.
	s2 := newServer(t, answer{status: 202, headers: map[string]string{"Content-Type": "application/json"}, body: opJSON})
	if _, err := client(t, s2.URL).DeleteService(context.Background(), "web", WithIdempotencyKey("mine-0123456789")); err != nil ||
		s2.requests()[0].idem != "mine-0123456789" {
		t.Fatalf("a caller's key: %v %+v", err, s2.requests())
	}
}

// What is retried: no answer; 429, 502, 503 and 504 unless the problem says
// not; any problem that says it is. What is not: anything else, and a wait
// past a minute.
func TestWhatIsRetried(t *testing.T) {
	for name, tc := range map[string]struct {
		answers  []answer
		attempts int
		code     string
	}{
		"409":                        {[]answer{problemAnswer(409, "lifecycle_conflict", "")}, 1, "lifecycle_conflict"},
		"409 marked retryable":       {[]answer{problemAnswer(409, "lifecycle_conflict", `,"retryable":true,"retry_after":0`)}, 3, "lifecycle_conflict"},
		"503 marked not retryable":   {[]answer{problemAnswer(503, "service_unavailable", `,"retryable":false`)}, 1, "service_unavailable"},
		"429 quota":                  {[]answer{problemAnswer(429, "quota_exceeded", `,"retryable":false`)}, 1, "quota_exceeded"},
		"504 not the API's":          {[]answer{{status: 504, body: "<html>gateway</html>"}}, 3, "unexpected_response"},
		"503 waits past a minute":    {[]answer{problemAnswer(503, "service_unavailable", `,"retryable":true,"retry_after":61`)}, 1, "service_unavailable"},
		"a Retry-After header of 2m": {[]answer{{status: 429, headers: map[string]string{"Retry-After": "120"}}}, 1, "unexpected_response"},
	} {
		t.Run(name, func(t *testing.T) {
			s := newServer(t, tc.answers...)
			_, err := client(t, s.URL).GetEnvironment(context.Background())
			var e *Error
			if !errors.As(err, &e) || e.Code != tc.code || len(s.requests()) != tc.attempts || e.Attempts != tc.attempts {
				t.Fatalf("%v; %d attempts, want %d", err, len(s.requests()), tc.attempts)
			}
		})
	}
}

// A problem's fields reach the error; an answer that is not the API's is
// unexpected_response, its text cut short.
func TestErrorsCarryTheProblem(t *testing.T) {
	s := newServer(t, problemAnswer(422, "invalid_params", `,"detail":"bad","resource_id":"srv_1","operation_id":"op_2",`+
		`"limit":{"name":"services","value":5},"invalid_params":[{"name":"trigger","code":"unsupported","guidance":"api or cli"}]`))
	_, err := client(t, s.URL).GetEnvironment(context.Background())
	var e *Error
	if !errors.As(err, &e) || e.Status != 422 || e.Detail != "bad" || e.RequestID != "req_x" || e.ResourceID != "srv_1" ||
		e.OperationID != "op_2" || e.Limit == nil || e.Limit.Value != 5 || len(e.InvalidParams) != 1 || e.InvalidParams[0].Name != "trigger" ||
		!strings.Contains(err.Error(), "trigger unsupported: api or cli") {
		t.Fatalf("the problem: %#v", err)
	}
	s2 := newServer(t, answer{status: 400, headers: map[string]string{"Content-Type": "text/html"}, body: strings.Repeat("<p>x</p> ", 100)})
	_, err = client(t, s2.URL).GetEnvironment(context.Background())
	if !errors.As(err, &e) || e.Code != "unexpected_response" || e.Status != 400 || len(e.Detail) > 300 {
		t.Fatalf("not the API's: %#v", err)
	}
	// A 2xx whose body does not parse is no answer of the API's either.
	s3 := newServer(t, answer{status: 200, headers: map[string]string{"Content-Type": "application/json"}, body: "{"})
	if _, err := client(t, s3.URL).GetEnvironment(context.Background()); !errors.As(err, &e) || e.Code != "unexpected_response" {
		t.Fatalf("a body that does not parse: %v", err)
	}
}

// A call with no answer is retried, then is a ConnectionError.
func TestNoAnswer(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	var n atomic.Int32
	go func() {
		for {
			conn, err := l.Accept()
			if err != nil {
				return
			}
			n.Add(1)
			conn.Close()
		}
	}()
	defer l.Close()
	_, err = client(t, "http://"+l.Addr().String()).GetEnvironment(context.Background())
	var ce *ConnectionError
	if !errors.As(err, &ce) || ce.Attempts != 3 || n.Load() != 3 || ce.Operation != "getEnvironment" {
		t.Fatalf("%v; %d connections", err, n.Load())
	}
	// A timeout says so.
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { time.Sleep(300 * time.Millisecond) }))
	defer slow.Close()
	_, err = client(t, slow.URL, WithTimeout(50*time.Millisecond), WithMaxRetries(0)).GetEnvironment(context.Background())
	if !errors.As(err, &ce) || !ce.TimedOut {
		t.Fatalf("a timeout: %v", err)
	}
	// The caller's cancellation is the caller's, not retried.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := client(t, slow.URL).GetEnvironment(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled: %v", err)
	}
}

// The key goes only to the API: a redirect is not followed.
func TestNoRedirectIsFollowed(t *testing.T) {
	var elsewhere atomic.Int32
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { elsewhere.Add(1) }))
	defer other.Close()
	s := newServer(t, answer{status: 302, headers: map[string]string{"Location": other.URL + "/steal"}})
	_, err := client(t, s.URL).GetEnvironment(context.Background())
	var e *Error
	if !errors.As(err, &e) || e.Status != 302 || elsewhere.Load() != 0 {
		t.Fatalf("a redirect: %v; the other host took %d", err, elsewhere.Load())
	}
}

// A key goes over https, or to this machine.
func TestTheBaseURL(t *testing.T) {
	for u, ok := range map[string]bool{"https://compute-dev.impulse.host/compute/v1": true, "http://127.0.0.1:8080/compute/v1": true,
		"http://localhost/compute/v1": true, "http://[::1]:9/x": true, "http://compute-dev.impulse.host/compute/v1": false,
		"ftp://x/y": false, "not a url": false, "https://": false} {
		if err := CheckBaseURL(u); (err == nil) != ok {
			t.Errorf("%s: %v", u, err)
		}
	}
	t.Setenv("COMPUTE_API_KEY", "")
	if _, err := New(WithBaseURL("https://x/compute/v1")); err == nil {
		t.Error("a client with no key")
	}
	t.Setenv("COMPUTE_API_KEY", testKey)
	t.Setenv("COMPUTE_API_URL", "https://example.test/compute/v1/")
	c, err := New()
	if err != nil || c.BaseURL() != "https://example.test/compute/v1" {
		t.Errorf("from the environment: %v %v", c, err)
	}
}

// A raw answer is the caller's to read; a stream of bytes is sent once, a
// body that can be read again is retried.
func TestRawAnswersAndBinaryBodies(t *testing.T) {
	s := newServer(t, answer{status: 200, headers: map[string]string{"Content-Type": "text/event-stream"}, body: "event: log\ndata: {}\n\n"})
	resp, err := client(t, s.URL).StreamLogs(context.Background(), &StreamLogsParams{Workload: Ptr("web"), Follow: Ptr(true), Limit: Ptr(int64(5)),
		LastEventID: Ptr("abc")})
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if string(b) != "event: log\ndata: {}\n\n" || s.requests()[0].query != "follow=true&limit=5&workload=web" {
		t.Fatalf("a stream: %q %+v", b, s.requests())
	}
	fail := []answer{{status: 503}, {status: 204}}
	s2 := newServer(t, fail...)
	if err := client(t, s2.URL).WriteFile(context.Background(), "sbx_1", &WriteFileParams{Path: Ptr("/a")}, strings.NewReader("hello")); err != nil {
		t.Fatalf("a seekable body: %v", err)
	}
	got := s2.requests()
	if len(got) != 2 || string(got[1].body) != "hello" || got[1].contentType != "application/octet-stream" {
		t.Fatalf("a seekable body's retry: %+v", got)
	}
	s3 := newServer(t, fail...)
	pr, pw := io.Pipe()
	go func() { pw.Write([]byte("hello")); pw.Close() }()
	if err := client(t, s3.URL).WriteFile(context.Background(), "sbx_1", nil, pr); err == nil || len(s3.requests()) != 1 {
		t.Fatalf("a stream's body is sent once: %v %d", err, len(s3.requests()))
	}
}

// A wait polls until the operation is terminal.
func TestWaitOperation(t *testing.T) {
	running := strings.Replace(opJSON, `"state":"queued"`, `"state":"running"`, 1)
	done := strings.Replace(strings.Replace(opJSON, `"state":"queued"`, `"state":"failed"`, 1), `"terminal":false`, `"terminal":true,"reason_code":"build_failed"`, 1)
	j := map[string]string{"Content-Type": "application/json"}
	s := newServer(t, answer{200, j, opJSON}, answer{200, j, running}, answer{200, j, done})
	var states []string
	op, err := client(t, s.URL).WaitOperation(context.Background(), "op_01", func(o *Operation) { states = append(states, o.State) })
	if err != nil || op.State != "failed" || *op.ReasonCode != "build_failed" || strings.Join(states, ",") != "queued,running,failed" ||
		s.requests()[0].path != "/operations/op_01" {
		t.Fatalf("a wait: %+v %v %v", op, err, states)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	s2 := newServer(t, answer{200, j, opJSON})
	if _, err := client(t, s2.URL).WaitOperation(ctx, "op_01", nil); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("a wait past its context: %v", err)
	}
}

// An upload reserves, then PUTs exactly its bytes to the signed URL, never
// with the key; a URL that expired is signed anew under the same key.
func TestUpload(t *testing.T) {
	data := bytes.Repeat([]byte("x"), 10_000)
	sum := sha256.Sum256(data)
	var puts []seen
	var mu sync.Mutex
	putStatus := []int{403, 500, 200}
	blobs := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		puts = append(puts, seen{method: r.Method, path: r.URL.Path, query: r.URL.RawQuery, auth: r.Header.Get("Authorization"), body: b,
			contentType: r.Header.Get("X-Extra")})
		st := putStatus[min(len(puts)-1, len(putStatus)-1)]
		mu.Unlock()
		w.WriteHeader(st)
	}))
	defer blobs.Close()
	var signs atomic.Int32
	var idems sync.Map
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := signs.Add(1)
		idems.Store(r.Header.Get("Idempotency-Key"), true)
		var req map[string]any
		json.NewDecoder(r.Body).Decode(&req)
		if r.URL.Path != "/uploads" || req["size_bytes"] != float64(len(data)) || req["sha256"] != hex.EncodeToString(sum[:]) ||
			req["content_type"] != "application/gzip" {
			w.WriteHeader(400)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(201)
		json.NewEncoder(w).Encode(map[string]any{"id": "upl_01", "put_url": blobs.URL + "/b/upl_01?sig=" + itoa(int(n)),
			"put_headers": map[string]string{"Content-Length": itoa(len(data)), "X-Extra": "yes"}, "expires_at": "2026-11-11T01:00:00Z"})
	}))
	defer api.Close()
	up, err := client(t, api.URL).Upload(context.Background(), bytes.NewReader(data), int64(len(data)), hex.EncodeToString(sum[:]), "application/gzip")
	if err != nil || up.ID != "upl_01" {
		t.Fatalf("the upload: %+v %v", up, err)
	}
	n := 0
	idems.Range(func(_, _ any) bool { n++; return true })
	if signs.Load() != 2 || n != 1 || len(puts) != 3 || puts[0].query != "sig=1" || puts[1].query != "sig=2" || puts[2].query != "sig=2" {
		t.Fatalf("signed %d times under %d keys; PUTs %+v", signs.Load(), n, puts)
	}
	for _, p := range puts {
		if p.method != "PUT" || p.auth != "" || !bytes.Equal(p.body, data) || p.contentType != "yes" {
			t.Fatalf("a PUT: %s %q auth %q, %d bytes", p.method, p.query, p.auth, len(p.body))
		}
	}
}
