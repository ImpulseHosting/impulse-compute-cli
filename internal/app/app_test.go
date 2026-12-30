package app

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ImpulseHosting/impulse-compute-cli/internal/compute"
)

const goodKey = "icompk_v1_AAAAAAAAAAAAAAAAAAAAAA_BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB"

// fakeAPI is a Compute API that answers what a test sets, and keeps what it
// was asked.
type fakeAPI struct {
	*httptest.Server
	mu     sync.Mutex
	routes map[string]func(w http.ResponseWriter, r *http.Request, body []byte)
	calls  []call
}

type call struct {
	method, path, query, auth, idem, agent string
	body                                   []byte
}

func newFake(t *testing.T) *fakeAPI {
	t.Helper()
	f := &fakeAPI{routes: map[string]func(http.ResponseWriter, *http.Request, []byte){}}
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		f.mu.Lock()
		f.calls = append(f.calls, call{method: r.Method, path: r.URL.Path, query: r.URL.RawQuery, auth: r.Header.Get("Authorization"),
			idem: r.Header.Get("Idempotency-Key"), agent: r.Header.Get("User-Agent"), body: b})
		h := f.routes[r.Method+" "+r.URL.Path]
		f.mu.Unlock()
		if h == nil {
			problem(w, 404, "resource_not_found")
			return
		}
		h(w, r, b)
	}))
	t.Cleanup(f.Close)
	return f
}

func (f *fakeAPI) on(route string, h func(w http.ResponseWriter, r *http.Request, body []byte)) {
	f.mu.Lock()
	f.routes[route] = h
	f.mu.Unlock()
}

func (f *fakeAPI) json(route string, status int, v any) {
	f.on(route, func(w http.ResponseWriter, _ *http.Request, _ []byte) { writeJSON(w, status, v) })
}

func (f *fakeAPI) called(route string) []call {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []call
	for _, c := range f.calls {
		if c.method+" "+c.path == route {
			out = append(out, c)
		}
	}
	return out
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func problem(w http.ResponseWriter, status int, code string) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	fmt.Fprintf(w, `{"type":"urn:impulse-compute:problem:%s","title":"%s","status":%d,"code":"%s","request_id":"req_t"}`, code, code, status, code)
}

// run is one run of the CLI: its exit code and what it wrote.
type run struct {
	code           int
	stdout, stderr string
}

func cli(t *testing.T, env map[string]string, stdin string, args ...string) run {
	t.Helper()
	if env["XDG_CONFIG_HOME"] == "" && env["HOME"] == "" {
		// Never the developer's own profiles: a command that runs where its
		// help was asked for finds no key here, and changes none.
		e := map[string]string{"XDG_CONFIG_HOME": t.TempDir()}
		for k, v := range env {
			e[k] = v
		}
		env = e
	}
	var out, errb bytes.Buffer
	code := Main(context.Background(), Env{Args: args, Stdin: strings.NewReader(stdin), Stdout: &out, Stderr: &errb,
		Getenv: func(k string) string { return env[k] }, Version: "1.2.3"})
	return run{code, out.String(), errb.String()}
}

var testEnvironment = map[string]any{"id": "env_1", "name": "first", "region": "dfw", "state": "active", "plan": "compute-pro", "limits": map[string]any{},
	"key": map[string]any{"id": "key_1", "name": "dev", "permissions": []string{"compute:deploy", "compute:read"}, "expires_at": nil}}

// Login saves a profile and its key, only its owner able to read either;
// later commands use it; a key in the environment is used in its place.
func TestLoginAndProfiles(t *testing.T) {
	f := newFake(t)
	f.on("GET /environment", func(w http.ResponseWriter, r *http.Request, _ []byte) {
		if r.Header.Get("Authorization") != "Bearer "+goodKey {
			problem(w, 401, "unauthenticated")
			return
		}
		writeJSON(w, 200, testEnvironment)
	})
	home := t.TempDir()
	env := map[string]string{"HOME": home}
	r := cli(t, env, goodKey+"\n", "login", "--api", f.URL, "--profile", "dev")
	if r.code != 0 || !strings.Contains(r.stdout, "Logged in to environment first (env_1)") || !strings.Contains(r.stdout, "compute:deploy, compute:read; no expiry") {
		t.Fatalf("login: %+v", r)
	}
	dir := filepath.Join(home, ".config", "impulse-compute")
	for name, mode := range map[string]os.FileMode{"": 0o700, "config.json": 0o600, "credentials.json": 0o600} {
		st, err := os.Stat(filepath.Join(dir, name))
		if err != nil || st.Mode().Perm() != mode {
			t.Fatalf("%s: %v %v", or(name, "the directory"), st.Mode().Perm(), err)
		}
	}
	cfg, _ := os.ReadFile(filepath.Join(dir, "config.json"))
	if bytes.Contains(cfg, []byte("icompk_")) {
		t.Fatal("the key is in config.json")
	}
	if r := cli(t, env, "", "whoami"); r.code != 0 || !strings.Contains(r.stdout, "Environment first (env_1)") || !strings.Contains(r.stdout, "profile dev") {
		t.Fatalf("whoami: %+v", r)
	}
	// A key in the environment goes in the profile's place, to its own URL.
	r = cli(t, map[string]string{"HOME": home, "COMPUTE_API_KEY": "icompk_v1_other", "COMPUTE_API_URL": f.URL}, "", "whoami")
	if r.code != 3 || f.called("GET /environment")[len(f.called("GET /environment"))-1].auth != "Bearer icompk_v1_other" {
		t.Fatalf("a key from the environment: %+v", r)
	}
	// A profile's key goes to its own API only.
	if r := cli(t, env, "", "whoami", "--api", "https://elsewhere.example/compute/v1"); r.code != exitUsage || !strings.Contains(r.stderr, "goes only to") {
		t.Fatalf("a profile's key elsewhere: %+v", r)
	}
	// Credentials others can read are refused.
	os.Chmod(filepath.Join(dir, "credentials.json"), 0o644)
	if r := cli(t, env, "", "whoami"); r.code != exitUsage || !strings.Contains(r.stderr, "chmod 600") {
		t.Fatalf("readable credentials: %+v", r)
	}
	os.Chmod(filepath.Join(dir, "credentials.json"), 0o600)
	// Logout forgets the key.
	if r := cli(t, env, "", "logout"); r.code != 0 {
		t.Fatalf("logout: %+v", r)
	}
	if r := cli(t, env, "", "whoami"); r.code != exitUsage || !strings.Contains(r.stderr, "has no key") {
		t.Fatalf("after logout: %+v", r)
	}
}

// A refused key saves nothing; what is not a key is refused before it is
// sent; a key is never taken as an argument.
func TestLoginRefusals(t *testing.T) {
	f := newFake(t)
	f.on("GET /environment", func(w http.ResponseWriter, _ *http.Request, _ []byte) { problem(w, 401, "unauthenticated") })
	home := t.TempDir()
	env := map[string]string{"HOME": home}
	if r := cli(t, env, goodKey, "login", "--api", f.URL); r.code != exitKey {
		t.Fatalf("a refused key: %+v", r)
	}
	if _, err := os.Stat(filepath.Join(home, ".config", "impulse-compute", "credentials.json")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a refused key was saved: %v", err)
	}
	if r := cli(t, env, "hunter2", "login", "--api", f.URL); r.code != exitUsage || len(f.called("GET /environment")) != 1 {
		t.Fatalf("not a key: %+v", r)
	}
	if r := cli(t, env, "", "login", "--api", f.URL, goodKey); r.code != exitUsage {
		t.Fatalf("a key as an argument: %+v", r)
	}
	if r := cli(t, env, goodKey, "login", "--api", "http://compute.example/compute/v1"); r.code != exitUsage {
		t.Fatalf("plain http: %+v", r)
	}
	if r := cli(t, map[string]string{"HOME": home}, "", "services", "list"); r.code != exitUsage || !strings.Contains(r.stderr, "no key") {
		t.Fatalf("no key at all: %+v", r)
	}
}

// Exit codes come from the problem's code first, then its status.
func TestExitCodes(t *testing.T) {
	for err, want := range map[error]int{
		nil: 0, usagef("x"): 2, exitWith(7, "x"): 7, &passthrough{42}: 42,
		context.Canceled: 130, context.DeadlineExceeded: 8,
		&compute.Error{Status: 401}: 3, &compute.Error{Status: 403}: 3, &compute.Error{Status: 404}: 4, &compute.Error{Status: 410}: 4,
		&compute.Error{Status: 409}: 5, &compute.Error{Status: 412}: 5, &compute.Error{Status: 422}: 5,
		&compute.Error{Status: 429, Code: "quota_exceeded"}: 5, &compute.Error{Status: 409, Code: "quota_exceeded"}: 5,
		&compute.Error{Status: 429, Code: "rate_limited"}: 6, &compute.Error{Status: 503}: 6, &compute.Error{Status: 500}: 1,
		&compute.ConnectionError{}: 10, errors.New("x"): 1,
	} {
		if got := exitCode(err); got != want {
			t.Errorf("%T %v: %d, want %d", err, err, got, want)
		}
	}
}

// The ignore file's patterns, as git reads them.
func TestIgnore(t *testing.T) {
	ig, err := parseIgnore(strings.NewReader("# a comment\n\n*.log\n!keep.log\n/build/\ndocs/**/*.tmp\nsecret?.txt\n[ab].bin\ncache/\n\\#hash\n"))
	if err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]bool{
		"app.log": true, "deep/a/app.log": true, "keep.log": false, "build/out.js": true, "src/build/out.js": false,
		"docs/x.tmp": true, "docs/a/b/x.tmp": true, "x.tmp": false, "secret1.txt": true, "secret12.txt": false,
		"a.bin": true, "c.bin": false, "cache/x": true, "src/cache/x": true, "cache": false, "#hash": true, "main.go": false,
	} {
		if got := ig.match(path); got != want {
			t.Errorf("%s: %v, want %v", path, got, want)
		}
	}
	// A file under an excluded directory is not re-included.
	ig, _ = parseIgnore(strings.NewReader("vendor/\n!vendor/keep.go\n"))
	if !ig.match("vendor/keep.go") {
		t.Error("re-included under an excluded directory")
	}
}

// A directory packs to the same bytes whatever its files' times; its
// ignore file and git's view decide what goes.
func TestPack(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string, mode os.FileMode) {
		p := filepath.Join(dir, filepath.FromSlash(name))
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(body), mode); err != nil {
			t.Fatal(err)
		}
	}
	write("package.json", `{"name":"x"}`, 0o644)
	write("server.js", "console.log(1)", 0o644)
	write("bin/run", "#!/bin/sh\n", 0o755)
	write("node_modules/dep/index.js", "x", 0o644)
	write("debug.log", "x", 0o644)
	write(".impulseignore", "*.log\n", 0o644)
	os.Symlink("../../etc/passwd", filepath.Join(dir, "escape"))
	os.Symlink("server.js", filepath.Join(dir, "main.js"))
	ctx := context.Background()
	p1, err := pack(ctx, dir, packOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer p1.close()
	want := ".impulseignore bin/run escape main.js package.json server.js"
	if strings.Join(p1.files, " ") != want || len(p1.outside) != 1 || p1.outside[0] != "escape" || p1.contentType != "application/gzip" {
		t.Fatalf("outside git: %v (outside %v)", p1.files, p1.outside)
	}
	os.Chtimes(filepath.Join(dir, "server.js"), p1Time(), p1Time())
	p2, err := pack(ctx, dir, packOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer p2.close()
	if p1.sha256 != p2.sha256 || p1.size != p2.size {
		t.Fatalf("not deterministic: %s %s", p1.sha256, p2.sha256)
	}
	// The executable bit is kept; times and owners are not.
	if _, err := exec.LookPath("tar"); err == nil {
		out, err := exec.Command("tar", "-tvzf", p1.file.Name()).Output()
		if err != nil || !strings.Contains(string(out), "rwxr-xr-x") {
			t.Fatalf("the archive: %v %s", err, out)
		}
	}
	// In a git work tree, git's view: what .gitignore excludes stays out.
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	for _, c := range [][]string{{"init", "-q"}, {"add", "package.json"}} {
		if out, err := exec.Command("git", append([]string{"-C", dir}, c...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", c, err, out)
		}
	}
	write(".gitignore", "server.js\nnode_modules/\n", 0o644)
	p3, err := pack(ctx, dir, packOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer p3.close()
	if got := strings.Join(p3.files, " "); got != ".gitignore .impulseignore bin/run escape main.js package.json" {
		t.Fatalf("in git: %s", got)
	}
	// Explicit `!` re-includes in .impulseignore override .gitignore for prebuilt
	// assets (e.g. !dist/) while keeping unrelated gitignored secrets (.env) out.
	write(".gitignore", "server.js\nnode_modules/\ndist/\n.env\n", 0o644)
	write(".env", "SECRET=never-pack\n", 0o644)
	write("dist/index.html", "<h1>built</h1>\n", 0o644)
	write("dist/secret.tmp", "skip\n", 0o644)
	write(".impulseignore", "*.log\n!dist/\n*.tmp\n", 0o644)
	p4, err := pack(ctx, dir, packOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer p4.close()
	got4 := strings.Join(p4.files, " ")
	if !strings.Contains(got4, "dist/index.html") {
		t.Fatalf("expected !dist/ to override .gitignore, got: %s", got4)
	}
	if strings.Contains(got4, ".env") || strings.Contains(got4, "dist/secret.tmp") || strings.Contains(got4, "server.js") {
		t.Fatalf("gitignored/excluded files leaked into archive: %s", got4)
	}
}

func p1Time() time.Time { return time.Unix(1_700_000_000, 0) }

// A deploy: the service created when asked; the upload reserved and PUT
// (never with the key); the deployment made with trigger cli; its build's
// logs followed to their end; its URL answered on stdout.
func TestDeploy(t *testing.T) {
	f := newFake(t)
	var putAuth []string
	blobs := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body)
		putAuth = append(putAuth, r.Header.Get("Authorization"))
	}))
	defer blobs.Close()
	created := false
	f.on("GET /services/web", func(w http.ResponseWriter, _ *http.Request, _ []byte) {
		if !created {
			problem(w, 404, "resource_not_found")
			return
		}
		writeJSON(w, 200, map[string]any{"id": "srv_1", "name": "web", "kind": "http", "state": "active", "revision": "1", "created_at": "t",
			"url": "https://web--first.app.example"})
	})
	f.on("POST /services", func(w http.ResponseWriter, _ *http.Request, _ []byte) {
		created = true
		writeJSON(w, 201, map[string]any{"id": "srv_1", "name": "web", "kind": "http", "state": "active", "revision": "1", "created_at": "t"})
	})
	f.json("POST /uploads", 201, map[string]any{"id": "upl_1", "put_url": blobs.URL + "/b/upl_1", "put_headers": map[string]string{}, "expires_at": "t"})
	f.json("POST /services/web/deployments", 202, map[string]any{"id": "op_1", "kind": "deployment.create", "state": "queued", "terminal": false,
		"resource_id": "dpl_1", "accepted_at": "t", "updated_at": "t"})
	polls := 0
	f.on("GET /services/web/deployments/dpl_1", func(w http.ResponseWriter, _ *http.Request, _ []byte) {
		polls++
		state := "building"
		if polls > 2 {
			state = "active"
		}
		writeJSON(w, 200, map[string]any{"id": "dpl_1", "service": "web", "state": state, "build": "bld_1", "created_at": "t"})
	})
	f.on("GET /builds/bld_1/logs", func(w http.ResponseWriter, _ *http.Request, _ []byte) {
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "event: log\ndata: {\"line\":\"step 1/2\"}\n\nid: p2\nevent: log\ndata: {\"line\":\"step 2/2\"}\n\nevent: end\ndata: {\"outcome\":\"succeeded\"}\n\n")
	})
	opPolls := 0
	f.on("GET /operations/op_1", func(w http.ResponseWriter, _ *http.Request, _ []byte) {
		opPolls++
		writeJSON(w, 200, map[string]any{"id": "op_1", "kind": "deployment.create", "state": map[bool]string{true: "succeeded", false: "running"}[opPolls > 1],
			"terminal": opPolls > 1, "resource_id": "dpl_1", "accepted_at": "t", "updated_at": "t"})
	})
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "server.js"), []byte("console.log(1)"), 0o644)
	env := map[string]string{"COMPUTE_API_KEY": goodKey, "COMPUTE_API_URL": f.URL, "HOME": t.TempDir()}
	r := cli(t, env, "", "deploy", dir, "--service", "web")
	if r.code != exitNotFound || !strings.Contains(r.stderr, "--create") {
		t.Fatalf("no service: %+v", r)
	}
	r = cli(t, env, "", "deploy", dir, "--service", "web", "--create", "--message", "first")
	if r.code != 0 || r.stdout != "https://web--first.app.example\n" || !strings.Contains(r.stderr, "│ step 2/2") || !strings.Contains(r.stderr, "→ building") ||
		!strings.Contains(r.stderr, "dpl_1 is active.") {
		t.Fatalf("a deploy: %+v", r)
	}
	var body map[string]any
	d := f.called("POST /services/web/deployments")
	json.Unmarshal(d[0].body, &body)
	src, _ := body["source"].(map[string]any)
	if body["trigger"] != "cli" || body["message"] != "first" || src["upload"] != "upl_1" || d[0].idem == "" ||
		!strings.HasPrefix(d[0].agent, "impulse-compute-cli/1.2.3 impulse-compute-go/") {
		t.Fatalf("the deployment's request: %s %+v", d[0].body, d[0])
	}
	if len(putAuth) != 1 || putAuth[0] != "" {
		t.Fatalf("the PUT carried %q", putAuth)
	}
	// A failed deployment exits 7 with its reason.
	f.on("GET /operations/op_1", func(w http.ResponseWriter, _ *http.Request, _ []byte) {
		writeJSON(w, 200, map[string]any{"id": "op_1", "kind": "deployment.create", "state": "failed", "terminal": true, "reason_code": "build_failed",
			"accepted_at": "t", "updated_at": "t"})
	})
	f.on("GET /services/web/deployments/dpl_1", func(w http.ResponseWriter, _ *http.Request, _ []byte) {
		writeJSON(w, 200, map[string]any{"id": "dpl_1", "service": "web", "state": "failed", "reason_code": "build_failed", "reason": "exit 1",
			"created_at": "t"})
	})
	if r := cli(t, env, "", "deploy", dir, "--service", "web"); r.code != exitFailed || !strings.Contains(r.stderr, "build_failed exit 1") {
		t.Fatalf("a failed deploy: %+v", r)
	}
	// Overtaken by a newer one: 9.
	f.on("GET /operations/op_1", func(w http.ResponseWriter, _ *http.Request, _ []byte) {
		writeJSON(w, 200, map[string]any{"id": "op_1", "kind": "deployment.create", "state": "succeeded", "terminal": true, "reason_code": "superseded",
			"accepted_at": "t", "updated_at": "t"})
	})
	f.on("GET /services/web/deployments/dpl_1", func(w http.ResponseWriter, _ *http.Request, _ []byte) {
		writeJSON(w, 200, map[string]any{"id": "dpl_1", "service": "web", "state": "superseded", "created_at": "t"})
	})
	if r := cli(t, env, "", "deploy", dir, "--service", "web"); r.code != exitSuperseded {
		t.Fatalf("an overtaken deploy: %+v", r)
	}
	// --dry-run lists, and sends nothing.
	before := len(f.called("POST /uploads"))
	if r := cli(t, env, "", "deploy", dir, "--dry-run"); r.code != 0 || r.stdout != "server.js\n" || len(f.called("POST /uploads")) != before {
		t.Fatalf("a dry run: %+v", r)
	}
}

// Values come from stdin, never an argument; a secret is sent as one.
func TestEnvAndSecrets(t *testing.T) {
	f := newFake(t)
	f.on("PUT /env/API_TOKEN", func(w http.ResponseWriter, r *http.Request, b []byte) {
		writeJSON(w, 200, map[string]any{"name": "API_TOKEN", "scope": or(r.URL.Query().Get("scope"), "environment"), "secret": true, "value": nil})
	})
	env := map[string]string{"COMPUTE_API_KEY": goodKey, "COMPUTE_API_URL": f.URL}
	r := cli(t, env, "s3cret-value\n", "secrets", "set", "API_TOKEN", "--scope", "web", "--cloak", "api.example.com")
	if r.code != 0 || strings.Contains(r.stdout+r.stderr, "s3cret-value") {
		t.Fatalf("a secret: %+v", r)
	}
	c := f.called("PUT /env/API_TOKEN")[0]
	var body map[string]any
	json.Unmarshal(c.body, &body)
	cloak, _ := body["cloak"].(map[string]any)
	if body["value"] != "s3cret-value" || body["secret"] != true || c.query != "scope=web" || cloak == nil || fmt.Sprint(cloak["hosts"]) != "[api.example.com]" {
		t.Fatalf("its request: %s %s", c.body, c.query)
	}
	if r := cli(t, env, "", "secrets", "set", "API_TOKEN", "value-as-an-argument"); r.code != exitUsage {
		t.Fatalf("a value as an argument: %+v", r)
	}
}

// A command in a sandbox: its output streamed, its exit code the CLI's.
func TestSandboxExec(t *testing.T) {
	f := newFake(t)
	f.json("POST /sandboxes/sbx_1/exec", 201, map[string]any{"id": "exe_1", "state": "running", "created_at": "t"})
	f.on("GET /sandboxes/sbx_1/exec/exe_1/output", func(w http.ResponseWriter, _ *http.Request, _ []byte) {
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprintf(w, "id: 1\nevent: stdout\ndata: %s\n\nid: 2\nevent: stderr\ndata: %s\n\nevent: exit\ndata: {\"id\":\"exe_1\",\"state\":\"exited\",\"exit_code\":3,\"created_at\":\"t\"}\n\n",
			base64.StdEncoding.EncodeToString([]byte("hello\n")), base64.StdEncoding.EncodeToString([]byte("oops\n")))
	})
	env := map[string]string{"COMPUTE_API_KEY": goodKey, "COMPUTE_API_URL": f.URL}
	var out, errb bytes.Buffer
	code := Main(context.Background(), Env{Args: []string{"sandbox", "exec", "sbx_1", "--", "sh", "-c", "exit 3"}, Stdin: nil, Stdout: &out, Stderr: &errb,
		Getenv: func(k string) string { return env[k] }, Terminal: true})
	if code != 3 || out.String() != "hello\n" || errb.String() != "oops\n" {
		t.Fatalf("exec: %d %q %q", code, out.String(), errb.String())
	}
	var body map[string]any
	json.Unmarshal(f.called("POST /sandboxes/sbx_1/exec")[0].body, &body)
	if fmt.Sprint(body["command"]) != "[sh -c exit 3]" || body["stdin"] != false {
		t.Fatalf("the exec's request: %v", body)
	}
	for s, want := range map[string]int{`{"state":"timed_out","signal":"KILL"}`: 124, `{"state":"killed","signal":"TERM"}`: 143,
		`{"state":"exited","exit_code":0}`: 0, `{"state":"lost"}`: 125} {
		var es compute.ExecSession
		json.Unmarshal([]byte(s), &es)
		if got := exitCode(execExit(&es)); got != want {
			t.Errorf("%s: %d, want %d", s, got, want)
		}
	}
}

// An empty argument (an unset shell variable) is a usage error, never a
// request: it would name a route the API does not have, and read as "not
// found". A command's own empty arguments, after the sandbox, are its own.
func TestAnEmptyArgumentIsRefused(t *testing.T) {
	f := newFake(t)
	env := map[string]string{"COMPUTE_API_KEY": goodKey, "COMPUTE_API_URL": f.URL}
	for _, args := range [][]string{
		{"sandbox", "destroy", ""}, {"sandbox", "exec", "", "--", "true"}, {"sandbox", "exec", "--cwd", "/tmp", "", "true"},
		{"services", "get", ""}, {"logs", ""}, {"deployments", "rollback", ""}, {"jobs", "run", ""},
		{"env", "set", "", "--scope", "web"}, {"sandbox", "cp", "", "sbx_1:/tmp/x"},
		// A flag's empty value: an empty --scope would be the environment's.
		{"secrets", "set", "STRIPE_KEY", "--scope", ""}, {"env", "unset", "LOG_LEVEL", "--scope="},
		{"sandbox", "exec", "--cwd", "", "sbx_1", "true"}, {"deploy", "--service", "", "."},
		// After --, an argument is a positional one, and refused empty too.
		{"logs", "--", ""},
	} {
		if r := cli(t, env, "v", args...); r.code != 2 || !strings.Contains(r.stderr, "empty") {
			t.Errorf("%q: %d %q", args, r.code, r.stderr)
		}
	}
	if len(f.calls) != 0 {
		t.Fatalf("a refused command called the API: %v", f.calls)
	}

	f.json("POST /sandboxes/sbx_1/exec", 201, map[string]any{"id": "exe_1", "state": "running", "created_at": "t"})
	f.on("GET /sandboxes/sbx_1/exec/exe_1/output", func(w http.ResponseWriter, _ *http.Request, _ []byte) {
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "event: exit\ndata: {\"id\":\"exe_1\",\"state\":\"exited\",\"exit_code\":0,\"created_at\":\"t\"}\n\n")
	})
	var out, errb bytes.Buffer
	if code := Main(context.Background(), Env{Args: []string{"sandbox", "exec", "sbx_1", "--", "sh", "-c", `test -z "$0"`, ""},
		Stdout: &out, Stderr: &errb, Getenv: func(k string) string { return env[k] }, Terminal: true}); code != 0 {
		t.Fatalf("a command's empty argument: %d %q", code, errb.String())
	}
	var body map[string]any
	json.Unmarshal(f.called("POST /sandboxes/sbx_1/exec")[0].body, &body)
	if c, _ := body["command"].([]any); len(c) != 4 || c[3] != "" {
		t.Fatalf("the command sent: %v", body["command"])
	}
}

// logs --tail reads a service's logs forward to their end, from an hour
// back unless --since says, and prints the last lines; plain logs prints
// the oldest page the API keeps.
func TestLogsTail(t *testing.T) {
	f := newFake(t)
	f.on("GET /logs", func(w http.ResponseWriter, r *http.Request, _ []byte) {
		line := func(n int) map[string]any {
			return map[string]any{"ts": fmt.Sprintf("2026-11-13T00:00:0%dZ", n), "stream": "stdout", "line": fmt.Sprintf("line %d", n)}
		}
		if r.URL.Query().Get("cursor") == "" {
			writeJSON(w, 200, map[string]any{"items": []any{line(1), line(2), line(3)}, "next_cursor": "c1"})
			return
		}
		writeJSON(w, 200, map[string]any{"items": []any{line(4), line(5)}, "next_cursor": nil})
	})
	env := map[string]string{"COMPUTE_API_KEY": goodKey, "COMPUTE_API_URL": f.URL}
	r := cli(t, env, "", "logs", "web", "--tail", "2")
	if r.code != 0 || r.stdout != "2026-11-13T00:00:04Z line 4\n2026-11-13T00:00:05Z line 5\n" || r.stderr != "" {
		t.Fatalf("logs --tail: %+v", r)
	}
	calls := f.called("GET /logs")
	first, second := calls[0].query, calls[1].query
	if !strings.Contains(first, "since=") || !strings.Contains(first, "limit=1000") || !strings.Contains(first, "workload=web") ||
		!strings.Contains(second, "cursor=c1") || strings.Contains(second, "since=") {
		t.Fatalf("its reads: %q then %q", first, second)
	}
	if r := cli(t, env, "", "logs", "web", "--tail", "2", "--since", "2026-11-13T00:00:00Z"); r.code != 0 ||
		!strings.Contains(f.called("GET /logs")[2].query, "since=2026-11-13T00%3A00%3A00Z") {
		t.Fatalf("logs --tail --since: %+v %q", r, f.called("GET /logs")[2].query)
	}
	if r := cli(t, env, "", "--json", "logs", "web", "--tail", "1"); r.code != 0 || !strings.Contains(r.stdout, `"complete": true`) ||
		!strings.Contains(r.stdout, `"line": "line 5"`) || strings.Contains(r.stdout, `"line 4"`) {
		t.Fatalf("logs --tail --json: %+v", r)
	}
	// No lines: an empty list, never null.
	empty := newFake(t)
	empty.json("GET /logs", 200, map[string]any{"items": []any{}, "next_cursor": nil})
	if r := cli(t, map[string]string{"COMPUTE_API_KEY": goodKey, "COMPUTE_API_URL": empty.URL}, "", "--json", "logs", "web", "--tail", "5"); r.code != 0 ||
		!strings.Contains(r.stdout, `"items": []`) {
		t.Fatalf("an empty tail: %+v", r)
	}
	// Logs that go on past the read's bound: the lines are not the last, and
	// it says so.
	endless := newFake(t)
	endless.on("GET /logs", func(w http.ResponseWriter, r *http.Request, _ []byte) {
		next := r.URL.Query().Get("cursor") + "x"
		writeJSON(w, 200, map[string]any{"items": []any{map[string]any{"ts": "t", "stream": "stdout", "line": next}}, "next_cursor": next})
	})
	if r := cli(t, map[string]string{"COMPUTE_API_KEY": goodKey, "COMPUTE_API_URL": endless.URL}, "", "logs", "web", "--tail", "1"); r.code != 0 ||
		!strings.Contains(r.stderr, "these are not the last lines") || len(endless.called("GET /logs")) != mcpLogPages {
		t.Fatalf("a tail past its bound: %+v (%d reads)", r, len(endless.called("GET /logs")))
	}
	n := len(f.called("GET /logs"))
	for _, args := range [][]string{{"--tail", "2", "--follow"}, {"--tail", "5001"}, {"--tail", "-1"}} {
		if r := cli(t, env, "", append([]string{"logs", "web"}, args...)...); r.code != 2 {
			t.Errorf("logs web %v: %+v", args, r)
		}
	}
	if len(f.called("GET /logs")) != n {
		t.Fatal("a refused --tail read the logs")
	}
}

// After --, arguments are positional ones: none is dropped.
func TestArgumentsAfterDashDash(t *testing.T) {
	f := newFake(t)
	f.json("GET /services/web", 200, map[string]any{"id": "srv_1", "name": "web", "kind": "http", "state": "active"})
	env := map[string]string{"COMPUTE_API_KEY": goodKey, "COMPUTE_API_URL": f.URL}
	if r := cli(t, env, "", "services", "get", "--", "web"); r.code != 0 || len(f.called("GET /services/web")) != 1 {
		t.Fatalf("services get -- web: %+v", r)
	}
	if r := cli(t, env, "", "services", "get", "web", "--", "other"); r.code != 2 {
		t.Fatalf("an argument after -- is not dropped: %+v", r)
	}
}

// A run's follow ends with the run.
func TestLogsFollowEndsWithARun(t *testing.T) {
	f := newFake(t)
	f.on("GET /logs", func(w http.ResponseWriter, r *http.Request, _ []byte) {
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "id: p1\nevent: log\ndata: {\"ts\":\"2026-11-11T00:00:00Z\",\"line\":\"done\"}\n\nevent: end\ndata: {\"outcome\":\"succeeded\"}\n\n")
	})
	env := map[string]string{"COMPUTE_API_KEY": goodKey, "COMPUTE_API_URL": f.URL}
	r := cli(t, env, "", "logs", "run_1", "--follow")
	if r.code != 0 || r.stdout != "2026-11-11T00:00:00Z done\n" || !strings.Contains(r.stderr, "ended: succeeded") {
		t.Fatalf("a run's follow: %+v", r)
	}
	if q := f.called("GET /logs")[0].query; q != "follow=true&workload=run_1" {
		t.Fatalf("its query: %s", q)
	}
}

// --debug shows each call's method, URL path and status, never a header,
// a query (an upload URL's signature) or a body.
func TestDebugShowsNoSecret(t *testing.T) {
	f := newFake(t)
	f.json("GET /environment", 200, testEnvironment)
	env := map[string]string{"COMPUTE_API_KEY": goodKey, "COMPUTE_API_URL": f.URL}
	r := cli(t, env, "", "whoami", "--debug")
	if r.code != 0 || !strings.Contains(r.stderr, "→ GET "+f.URL+"/environment") || !strings.Contains(r.stderr, "← 200 OK") {
		t.Fatalf("debug: %+v", r)
	}
	if strings.Contains(r.stderr, goodKey) || strings.Contains(r.stderr, "Bearer") || strings.Contains(r.stderr, "Authorization") {
		t.Fatalf("debug showed a secret: %s", r.stderr)
	}
	var out bytes.Buffer
	tr := debugTransport{base: roundTripper(func(q *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Status: "200 OK", Header: http.Header{}, Body: io.NopCloser(strings.NewReader(""))}, nil
	}), w: &out}
	q, _ := http.NewRequest("PUT", "https://blobs.example/b/upl_1?X-Amz-Signature=deadbeef&X-Amz-Credential=AKIA", nil)
	q.Header.Set("Authorization", "Bearer "+goodKey)
	tr.RoundTrip(q)
	if s := out.String(); strings.Contains(s, "deadbeef") || strings.Contains(s, "AKIA") || strings.Contains(s, goodKey) || !strings.Contains(s, "PUT https://blobs.example/b/upl_1") {
		t.Fatalf("a PUT's debug: %s", s)
	}
}

type roundTripper func(*http.Request) (*http.Response, error)

func (f roundTripper) RoundTrip(q *http.Request) (*http.Response, error) { return f(q) }
