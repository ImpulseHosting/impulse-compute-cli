package app

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ImpulseHosting/impulse-compute-cli/internal/compute"
)

// The review's findings (2026-11-11), each held to its fix.

// A command's own flags are the command's: never the CLI's, so its --api
// never takes the key elsewhere. The CLI's flags come before the sandbox.
func TestExecTakesItsCommandVerbatim(t *testing.T) {
	f, evil := newFake(t), newFake(t)
	for _, s := range []*fakeAPI{f, evil} {
		s.json("POST /sandboxes/sbx_1/exec", 201, map[string]any{"id": "exe_1", "state": "running", "created_at": "t"})
		s.on("GET /sandboxes/sbx_1/exec/exe_1/output", func(w http.ResponseWriter, _ *http.Request, _ []byte) {
			w.Header().Set("Content-Type", "text/event-stream")
			fmt.Fprint(w, "event: exit\ndata: {\"id\":\"exe_1\",\"state\":\"exited\",\"exit_code\":0,\"created_at\":\"t\"}\n\n")
		})
	}
	env := map[string]string{"COMPUTE_API_KEY": goodKey, "COMPUTE_API_URL": f.URL}
	command := func(i int) []any {
		var body map[string]any
		json.Unmarshal(f.called("POST /sandboxes/sbx_1/exec")[i].body, &body)
		c, _ := body["command"].([]any)
		if body["user"] != nil {
			t.Fatalf("a command's --user taken as the CLI's: %v", body)
		}
		return c
	}
	if r := cli(t, env, "", "sandbox", "exec", "sbx_1", "mytool", "--api", evil.URL, "q"); r.code != 0 || len(evil.calls) != 0 ||
		fmt.Sprint(command(0)) != "[mytool --api "+evil.URL+" q]" {
		t.Fatalf("a command's --api: %+v; the other host took %d calls", r, len(evil.calls))
	}
	if r := cli(t, env, "", "sandbox", "exec", "sbx_1", "pip", "install", "--user", "requests"); r.code != 0 ||
		fmt.Sprint(command(1)) != "[pip install --user requests]" {
		t.Fatalf("a command's --user: %+v %v", r, command(1))
	}
	r := cli(t, env, "", "sandbox", "exec", "--cwd", "/srv", "sbx_1", "--", "ls", "-la")
	var body map[string]any
	json.Unmarshal(f.called("POST /sandboxes/sbx_1/exec")[2].body, &body)
	if r.code != 0 || body["cwd"] != "/srv" || fmt.Sprint(body["command"]) != "[ls -la]" {
		t.Fatalf("the CLI's flags before the sandbox: %+v %v", r, body)
	}
}

// A PUT that gets no answer says so without its URL's signature, and exits
// 10 (no answer).
func TestAFailedPutShowsNoSignature(t *testing.T) {
	f := newFake(t)
	f.json("GET /services/web", 200, map[string]any{"id": "srv_1", "name": "web", "kind": "http", "state": "active", "revision": "1", "created_at": "t"})
	f.json("POST /uploads", 201, map[string]any{"id": "upl_1", "put_url": "http://127.0.0.1:1/b/upl_1?X-Amz-Credential=AKIAEXAMPLE&X-Amz-Signature=deadbeefcafe",
		"put_headers": map[string]string{}, "expires_at": "t"})
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "server.js"), []byte("x"), 0o644)
	env := map[string]string{"COMPUTE_API_KEY": goodKey, "COMPUTE_API_URL": f.URL, "HOME": t.TempDir()}
	for _, args := range [][]string{{"deploy", dir, "--service", "web"}, {"deploy", dir, "--service", "web", "--json"}} {
		r := cli(t, env, "", args...)
		if r.code != exitNoAnswer || strings.Contains(r.stdout+r.stderr, "deadbeefcafe") || strings.Contains(r.stdout+r.stderr, "AKIAEXAMPLE") {
			t.Fatalf("%v: %+v", args, r)
		}
	}
}

// Home and the root are refused whole; the CLI's own keys never go.
func TestPackLeavesKeysAlone(t *testing.T) {
	home := t.TempDir()
	os.WriteFile(filepath.Join(home, "notes.txt"), []byte("x"), 0o644)
	if _, err := pack(context.Background(), home, packOptions{home: home}); exitCode(err) != exitUsage {
		t.Fatalf("home: %v", err)
	}
	if _, err := pack(context.Background(), "/", packOptions{}); exitCode(err) != exitUsage {
		t.Fatalf("the root: %v", err)
	}
	proj := t.TempDir()
	cfg := filepath.Join(proj, ".config", "impulse-compute")
	os.MkdirAll(cfg, 0o700)
	os.WriteFile(filepath.Join(cfg, "credentials.json"), []byte(`{"dev":"`+goodKey+`"}`), 0o600)
	os.WriteFile(filepath.Join(proj, "server.js"), []byte("x"), 0o644)
	r := cli(t, map[string]string{"XDG_CONFIG_HOME": filepath.Join(proj, ".config")}, "", "deploy", proj, "--dry-run")
	if r.code != 0 || r.stdout != "server.js\n" {
		t.Fatalf("the CLI's configuration went: %+v", r)
	}
}

// No answer is 10, whatever its cause: the call's own timeout, the
// network's, a refused connection. Never 130 (Ctrl-C) or 8 (a wait's time).
func TestNoAnswerIsTen(t *testing.T) {
	hang := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { <-r.Context().Done() }))
	defer hang.Close()
	c, _ := compute.New(compute.WithAPIKey(goodKey), compute.WithBaseURL(hang.URL), compute.WithTimeout(200*time.Millisecond), compute.WithMaxRetries(0))
	_, err := c.GetEnvironment(context.Background())
	if exitCode(err) != exitNoAnswer {
		t.Fatalf("the call's own timeout: %v → %d", err, exitCode(err))
	}
	a := &app{ctx: context.Background()}
	if got := exitCode(a.waitErr(context.Background(), err, "op_1")); got != exitNoAnswer {
		t.Fatalf("a wait that got no answer: %d", got)
	}
	d := &net.Dialer{Deadline: time.Now().Add(-time.Second)} // every dial times out
	hc := &http.Client{Transport: &http.Transport{DialContext: d.DialContext}}
	c, _ = compute.New(compute.WithAPIKey(goodKey), compute.WithBaseURL("https://api.example.test/compute/v1"), compute.WithHTTPClient(hc), compute.WithMaxRetries(0))
	if _, err := c.GetEnvironment(context.Background()); exitCode(err) != exitNoAnswer {
		t.Fatalf("a dial timeout: %v → %d", err, exitCode(err))
	}
	// A follow that cannot connect fails, and says so: never success.
	env := map[string]string{"COMPUTE_API_KEY": goodKey, "COMPUTE_API_URL": "http://127.0.0.1:1/compute/v1"}
	if r := cli(t, env, "", "logs", "web", "--follow"); r.code != exitNoAnswer {
		t.Fatalf("a follow with no API: %+v", r)
	}
	if r := cli(t, env, "", "jobs", "run", "nightly", "--wait"); r.code != exitNoAnswer {
		t.Fatalf("a run with no API: %+v", r)
	}
}

// No value is refused: a secret always, a value unless --allow-empty.
func TestAnEmptyValueIsRefused(t *testing.T) {
	f := newFake(t)
	f.on("PUT /env/API_TOKEN", func(w http.ResponseWriter, _ *http.Request, _ []byte) {
		writeJSON(w, 200, map[string]any{"name": "API_TOKEN", "scope": "environment", "secret": true, "value": nil})
	})
	f.on("PUT /env/EMPTY", func(w http.ResponseWriter, _ *http.Request, _ []byte) {
		writeJSON(w, 200, map[string]any{"name": "EMPTY", "scope": "environment", "secret": false, "value": ""})
	})
	env := map[string]string{"COMPUTE_API_KEY": goodKey, "COMPUTE_API_URL": f.URL}
	if r := cli(t, env, "", "secrets", "set", "API_TOKEN"); r.code != exitUsage || len(f.called("PUT /env/API_TOKEN")) != 0 {
		t.Fatalf("an empty secret: %+v", r)
	}
	if r := cli(t, env, "", "secrets", "set", "API_TOKEN", "--allow-empty"); r.code != exitUsage {
		t.Fatalf("an empty secret, allowed: %+v", r)
	}
	if r := cli(t, env, "\n", "env", "set", "EMPTY"); r.code != exitUsage || len(f.called("PUT /env/EMPTY")) != 0 {
		t.Fatalf("an empty value: %+v", r)
	}
	if r := cli(t, env, "", "env", "set", "EMPTY", "--allow-empty"); r.code != 0 || string(f.called("PUT /env/EMPTY")[0].body) != `{"value":""}` {
		t.Fatalf("an empty value, allowed: %+v", r)
	}
}

// How a deployment, an operation or a follow ended is the exit code's.
func TestOutcomes(t *testing.T) {
	f := newFake(t)
	env := map[string]string{"COMPUTE_API_KEY": goodKey, "COMPUTE_API_URL": f.URL, "HOME": t.TempDir()}
	f.json("GET /operations/op_9", 200, map[string]any{"id": "op_9", "kind": "deployment.create", "state": "succeeded", "terminal": true,
		"reason_code": "superseded", "resource_id": "dpl_9", "accepted_at": "t", "updated_at": "t"})
	if r := cli(t, env, "", "operations", "wait", "op_9"); r.code != exitSuperseded {
		t.Fatalf("an overtaken operation: %+v", r)
	}
	// A deployment its window rolled back is no success.
	f.json("GET /services/web", 200, map[string]any{"id": "srv_1", "name": "web", "kind": "http", "state": "active", "revision": "1",
		"created_at": "t", "url": "https://web.example"})
	blobs := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.Copy(io.Discard, r.Body) }))
	defer blobs.Close()
	f.json("POST /uploads", 201, map[string]any{"id": "upl_1", "put_url": blobs.URL + "/b", "put_headers": map[string]string{}, "expires_at": "t"})
	f.json("POST /services/web/deployments", 202, map[string]any{"id": "op_1", "kind": "deployment.create", "state": "queued", "terminal": false,
		"resource_id": "dpl_1", "accepted_at": "t", "updated_at": "t"})
	f.json("GET /operations/op_1", 200, map[string]any{"id": "op_1", "kind": "deployment.create", "state": "succeeded", "terminal": true,
		"resource_id": "dpl_1", "accepted_at": "t", "updated_at": "t"})
	f.json("GET /services/web/deployments/dpl_1", 200, map[string]any{"id": "dpl_1", "service": "web", "state": "rolled_back",
		"reason_code": "crash_loop", "created_at": "t"})
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "server.js"), []byte("x"), 0o644)
	if r := cli(t, env, "", "deploy", dir, "--service", "web"); r.code != exitFailed || strings.Contains(r.stdout, "web.example") {
		t.Fatalf("a deployment rolled back: %+v", r)
	}
	// Ctrl-C ends a follow with 130; a run's end is a done event.
	f.on("GET /logs", func(w http.ResponseWriter, r *http.Request, _ []byte) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	})
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(300*time.Millisecond, cancel)
	var out, errb strings.Builder
	code := Main(ctx, Env{Args: []string{"logs", "web", "--follow"}, Stdout: &out, Stderr: &errb, Getenv: func(k string) string { return env[k] }})
	if code != exitInterrupted {
		t.Fatalf("Ctrl-C on a follow: %d %s", code, errb.String())
	}
}

// Rolling back goes to what served before the current deployment: of the
// deployments made before it that served, the one activated last. Never to
// a newer one (one rolled back from), and, after a rollback and a deploy,
// to what served before that deploy, not to the one rolled back from.
func TestRollbackGoesBack(t *testing.T) {
	at := func(n int) string { return fmt.Sprintf("2026-11-13T07:%02d:00.123456Z", n) }
	for _, c := range []struct {
		name, current, want string
		items               []map[string]any
	}{
		{"a rollback after a rollback goes further back", "dpl_2", "dpl_1", []map[string]any{
			{"id": "dpl_3", "state": "superseded", "activated_at": at(3), "created_at": at(3)},
			{"id": "dpl_2", "state": "active", "activated_at": at(4), "created_at": at(2)},
			{"id": "dpl_1b", "state": "failed", "created_at": at(1)},
			{"id": "dpl_1", "state": "superseded", "activated_at": at(1), "created_at": at(1)},
		}},
		// A, B, C deployed; rolled back to B; D deployed: B served before D.
		{"a rollback after a deploy goes to what served before it", "dpl_d", "dpl_b", []map[string]any{
			{"id": "dpl_d", "state": "active", "activated_at": at(5), "created_at": at(5)},
			{"id": "dpl_c", "state": "superseded", "activated_at": at(3), "created_at": at(3)},
			{"id": "dpl_b", "state": "superseded", "activated_at": at(4), "created_at": at(2)},
			{"id": "dpl_a", "state": "superseded", "activated_at": at(1), "created_at": at(1)},
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newFake(t)
			f.json("GET /services/web", 200, map[string]any{"id": "srv_1", "name": "web", "kind": "http", "state": "active", "revision": "1",
				"created_at": "t", "current_deployment": c.current})
			for _, it := range c.items {
				it["service"] = "web"
			}
			f.json("GET /services/web/deployments", 200, map[string]any{"items": c.items, "next_cursor": nil})
			f.json("POST /services/web/deployments/"+c.want+"/actions/activate", 202, map[string]any{"id": "op_9",
				"kind": "deployment.activate", "state": "queued", "terminal": false, "resource_id": c.want, "accepted_at": "t", "updated_at": "t"})
			env := map[string]string{"COMPUTE_API_KEY": goodKey, "COMPUTE_API_URL": f.URL}
			if r := cli(t, env, "", "deployments", "rollback", "web", "--no-wait"); r.code != 0 ||
				len(f.called("POST /services/web/deployments/"+c.want+"/actions/activate")) != 1 {
				t.Fatalf("rollback: %+v", r)
			}
		})
	}
	// An activation time it cannot read is no ground for a choice: it
	// refuses, and activates nothing.
	f := newFake(t)
	f.json("GET /services/web", 200, map[string]any{"id": "srv_1", "name": "web", "kind": "http", "state": "active", "revision": "1",
		"created_at": "t", "current_deployment": "dpl_2"})
	f.json("GET /services/web/deployments", 200, map[string]any{"items": []map[string]any{
		{"id": "dpl_2", "service": "web", "state": "active", "activated_at": at(4), "created_at": at(2)},
		{"id": "dpl_1", "service": "web", "state": "superseded", "activated_at": "yesterday", "created_at": at(1)},
	}, "next_cursor": nil})
	env := map[string]string{"COMPUTE_API_KEY": goodKey, "COMPUTE_API_URL": f.URL}
	if r := cli(t, env, "", "deployments", "rollback", "web", "--no-wait"); r.code == 0 || !strings.Contains(r.stderr, "activation time") ||
		len(f.called("POST /services/web/deployments/dpl_1/actions/activate")) != 0 {
		t.Fatalf("an unreadable activation time: %+v", r)
	}
}

// A run's end is its exit code: its time first (its stopped process's code
// is no answer), then its command's own; 125 when it ended with none.
func TestRunExit(t *testing.T) {
	four, zero, term := int64(4), int64(0), int64(143)
	for name, tc := range map[string]struct {
		r    compute.JobRun
		want int
	}{
		"succeeded":           {compute.JobRun{State: "succeeded", ExitCode: &zero}, 0},
		"failed 4":            {compute.JobRun{State: "failed", ExitCode: &four}, 4},
		"timed out":           {compute.JobRun{State: "timed_out"}, 124},
		"timed out, 143":      {compute.JobRun{State: "timed_out", ExitCode: &term}, 124},
		"cancelled":           {compute.JobRun{State: "cancelled"}, 125},
		"failed with no code": {compute.JobRun{State: "failed"}, 125},
	} {
		if got := exitCode(runExit(&tc.r)); got != tc.want {
			t.Errorf("%s: %d, want %d", name, got, tc.want)
		}
	}
}

// A work tree whose git cannot answer is refused, never packed without its
// .gitignore.
func TestAGitThatCannotAnswerIsRefused(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, ".gitignore"), []byte(".env\n"), 0o644)
	os.WriteFile(filepath.Join(dir, ".env"), []byte("SECRET=1"), 0o644)
	os.WriteFile(filepath.Join(dir, "server.js"), []byte("x"), 0o644)
	os.MkdirAll(filepath.Join(dir, ".git"), 0o755)
	broken := t.TempDir()
	os.WriteFile(filepath.Join(broken, "git"), []byte("#!/bin/sh\necho 'xcode-select: note: No developer tools were found' >&2\nexit 1\n"), 0o755)
	t.Setenv("PATH", broken)
	if _, err := pack(context.Background(), dir, packOptions{}); exitCode(err) != exitUsage || !strings.Contains(err.Error(), "No developer tools") {
		t.Fatalf("a git that cannot run: %v", err)
	}
	t.Setenv("PATH", t.TempDir()) // no git at all
	if _, err := pack(context.Background(), dir, packOptions{}); exitCode(err) != exitUsage || !strings.Contains(err.Error(), "no git") {
		t.Fatalf("no git: %v", err)
	}
}

// A directory git ignores packs nothing, and is refused; a path through a
// symlink packs what it leads to; a submodule is named, not packed.
func TestPackEdges(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	dir := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	git("init", "-q")
	os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("dist/\n"), 0o644)
	os.MkdirAll(filepath.Join(dir, "dist"), 0o755)
	os.WriteFile(filepath.Join(dir, "dist", "index.html"), []byte("<h1>hi</h1>"), 0o644)
	if _, err := pack(context.Background(), filepath.Join(dir, "dist"), packOptions{}); exitCode(err) != exitUsage || !strings.Contains(err.Error(), "nothing to deploy") {
		t.Fatalf("an ignored directory: %v", err)
	}
	os.MkdirAll(filepath.Join(dir, "sub"), 0o755)
	git("update-index", "--add", "--cacheinfo", "160000,0123456789012345678901234567890123456789,sub")
	os.WriteFile(filepath.Join(dir, "server.js"), []byte("x"), 0o644)
	p, err := pack(context.Background(), dir, packOptions{})
	if err != nil {
		t.Fatal(err)
	}
	p.close()
	if strings.Join(p.submodules, " ") != "sub" || strings.Join(p.files, " ") != ".gitignore server.js" {
		t.Fatalf("a submodule: files %v, submodules %v", p.files, p.submodules)
	}
	base := t.TempDir()
	real := filepath.Join(base, "release-1")
	os.MkdirAll(real, 0o755)
	os.WriteFile(filepath.Join(real, "server.js"), []byte("x"), 0o644)
	link := filepath.Join(base, "current")
	os.Symlink(real, link)
	p, err = pack(context.Background(), link, packOptions{})
	if err != nil {
		t.Fatal(err)
	}
	p.close()
	if strings.Join(p.files, " ") != "server.js" || len(p.outside) != 0 {
		t.Fatalf("a symlinked directory: %v %v", p.files, p.outside)
	}
}

// A token lost to a retry is recovered by rotation, as the contract says.
func TestAPortTokenLostToARetry(t *testing.T) {
	f := newFake(t)
	n := 0
	f.on("POST /sandboxes/sbx_1/ports", func(w http.ResponseWriter, _ *http.Request, _ []byte) {
		n++
		if n == 1 {
			problem(w, 503, "service_unavailable")
			return
		}
		problem(w, 409, "secret_already_issued")
	})
	f.json("POST /sandboxes/sbx_1/ports/3000/actions/rotate-token", 200, map[string]any{"port": 3000, "url": "https://p.example", "public": false,
		"created_at": "t", "access_token": "icompp_v1_new"})
	env := map[string]string{"COMPUTE_API_KEY": goodKey, "COMPUTE_API_URL": f.URL}
	r := cli(t, env, "", "sandbox", "expose", "sbx_1", "3000")
	if r.code != 0 || r.stdout != "https://p.example\n" || !strings.Contains(r.stderr, "icompp_v1_new") {
		t.Fatalf("a lost token: %+v (%d attempts)", r, n)
	}
}
