package app

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// session is how a test starts the MCP server.
type session struct {
	perms     []string
	readOnly  bool
	tools     string
	env       map[string]string
	cwd, home string
}

// mcpSession starts the MCP server against the fake API, and connects an
// in-memory client to it.
func mcpSession(t *testing.T, f *fakeAPI, o session) *mcp.ClientSession {
	t.Helper()
	if o.perms == nil {
		o.perms = allPerms
	}
	environment := map[string]any{"id": "env_1", "name": "first", "region": "dfw", "state": "active", "plan": "compute-pro", "limits": map[string]any{},
		"key": map[string]any{"id": "key_1", "name": "agent", "permissions": o.perms, "expires_at": nil}}
	f.json("GET /environment", 200, environment)
	if o.env == nil {
		o.env = map[string]string{}
	}
	a := &app{env: Env{Getenv: func(k string) string { return o.env[k] }, Version: "9.9.9"}, ctx: context.Background(), agent: "impulse-compute-mcp"}
	c, err := a.clientFor(f.URL, goodKey)
	if err != nil {
		t.Fatal(err)
	}
	e, err := c.GetEnvironment(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	s := a.newMCPServer(c, e, o.readOnly, o.tools, o.cwd, o.home)
	st, ct := mcp.NewInMemoryTransports()
	ss, err := s.server.Connect(context.Background(), st, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ss.Close() })
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil).Connect(context.Background(), ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cs.Close() })
	return cs
}

// ownSandbox answers the sandbox as one this server made.
func ownSandbox(f *fakeAPI, id string) {
	f.json("GET /sandboxes/"+id, 200, map[string]any{"id": id, "name": id, "template": "base", "state": "running", "user": "user", "expires_at": "t",
		"created_at": "t", "labels": map[string]string{mcpLabelKey: mcpLabelValue}})
}

func toolNames(t *testing.T, cs *mcp.ClientSession) []string {
	t.Helper()
	l, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tl := range l.Tools {
		names = append(names, tl.Name)
	}
	slices.Sort(names)
	return names
}

// callTool calls a tool, and answers its structured content (or its error).
func callTool(t *testing.T, cs *mcp.ClientSession, name string, args map[string]any) (map[string]any, string) {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	b, _ := json.Marshal(res)
	if strings.Contains(string(b), goodKey) {
		t.Fatalf("%s answered the key: %s", name, b)
	}
	if res.IsError {
		var text []string
		for _, c := range res.Content {
			if tc, ok := c.(*mcp.TextContent); ok {
				text = append(text, tc.Text)
			}
		}
		return nil, strings.Join(text, " ")
	}
	var out map[string]any
	sc, _ := json.Marshal(res.StructuredContent)
	json.Unmarshal(sc, &out)
	return out, ""
}

var allPerms = []string{"compute:read", "compute:deploy", "compute:manage", "compute:sandbox"}

// The tools listed are what the key may do: by its permissions, then by the
// flags; each annotated as the design says.
func TestMCPToolsFollowTheKey(t *testing.T) {
	f := newFake(t)
	all := toolNames(t, mcpSession(t, f, session{}))
	want := []string{"alert_list", "compute_deploy", "compute_deployments", "compute_env_list", "compute_env_set", "compute_job_run", "compute_operation",
		"compute_rollback", "compute_services", "domain_add", "domain_check", "domain_list", "environment_info", "logs_tail", "preview_list",
		"sandbox_create", "sandbox_destroy", "sandbox_exec", "sandbox_expose_port", "sandbox_list", "sandbox_list_files", "sandbox_read_file",
		"sandbox_write_file", "trace_get", "trace_list", "vulnerability_list"}
	if !slices.Equal(all, want) {
		t.Fatalf("every permission: %v", all)
	}
	readKey := toolNames(t, mcpSession(t, f, session{perms: []string{"compute:read"}}))
	if !slices.Equal(readKey, []string{"alert_list", "compute_deployments", "compute_env_list", "compute_operation", "compute_services", "domain_list", "environment_info",
		"logs_tail", "preview_list", "sandbox_list", "trace_get", "trace_list", "vulnerability_list"}) {
		t.Fatalf("a read key: %v", readKey)
	}
	readOnly := toolNames(t, mcpSession(t, f, session{readOnly: true}))
	if !slices.Equal(readOnly, []string{"alert_list", "compute_deployments", "compute_env_list", "compute_operation", "compute_services", "domain_list", "environment_info",
		"logs_tail", "preview_list", "sandbox_list", "sandbox_list_files", "sandbox_read_file", "trace_get", "trace_list", "vulnerability_list"}) {
		t.Fatalf("--read-only: %v", readOnly)
	}
	if only := toolNames(t, mcpSession(t, f, session{tools: "sandbox_create, sandbox_exec,nope"})); !slices.Equal(only, []string{"sandbox_create", "sandbox_exec"}) {
		t.Fatalf("--tools: %v", only)
	}
	l, _ := mcpSession(t, f, session{}).ListTools(context.Background(), nil)
	destructive := []string{"compute_env_set", "sandbox_destroy", "sandbox_write_file"}
	openWorld := []string{"compute_job_run", "domain_check", "sandbox_exec", "sandbox_expose_port"}
	for _, tl := range l.Tools {
		a := tl.Annotations
		d := a != nil && !a.ReadOnlyHint && (a.DestructiveHint == nil || *a.DestructiveHint)
		if d != slices.Contains(destructive, tl.Name) {
			t.Errorf("%s: destructive %v", tl.Name, d)
		}
		if a == nil || (a.ReadOnlyHint != slices.Contains(readOnly, tl.Name)) {
			t.Errorf("%s: read-only %v", tl.Name, a != nil && a.ReadOnlyHint)
		}
		if ow := a != nil && (a.OpenWorldHint == nil || *a.OpenWorldHint); ow != slices.Contains(openWorld, tl.Name) {
			t.Errorf("%s: open world %v", tl.Name, ow)
		}
	}
}

// A command's run: waited for, its output's end kept and the cut said, its
// output marked untrusted; a shell line runs with sh -c.
func TestMCPSandboxExec(t *testing.T) {
	f := newFake(t)
	ownSandbox(f, "sbx_1")
	big := strings.Repeat("x", 100<<10) + "THE END"
	f.on("POST /sandboxes/sbx_1/exec", func(w http.ResponseWriter, _ *http.Request, body []byte) {
		writeJSON(w, 200, map[string]any{"id": "exe_1", "state": "exited", "exit_code": 2, "stdout": big, "stderr": "warn", "created_at": "t"})
	})
	cs := mcpSession(t, f, session{})
	out, errText := callTool(t, cs, "sandbox_exec", map[string]any{"sandbox": "sbx_1", "shell": "npm test"})
	if errText != "" || out["exit_code"] != 2.0 || len(out["untrusted_stdout"].(string)) != 64<<10 ||
		!strings.HasSuffix(out["untrusted_stdout"].(string), "THE END") || out["stdout_cut_bytes"] != float64(len(big)-64<<10) || out["untrusted_stderr"] != "warn" {
		t.Fatalf("exec: %v %s", out["exit_code"], errText)
	}
	var body map[string]any
	json.Unmarshal(f.called("POST /sandboxes/sbx_1/exec")[0].body, &body)
	if strings.Join(toStrings(body["command"]), " ") != "sh -c npm test" || body["wait"] != true || body["timeout_seconds"] != 60.0 {
		t.Fatalf("its request: %v", body)
	}
	if _, errText := callTool(t, cs, "sandbox_exec", map[string]any{"sandbox": "sbx_1"}); !strings.Contains(errText, "give command") {
		t.Fatalf("no command: %q", errText)
	}
}

func toStrings(v any) []string {
	var out []string
	for _, x := range v.([]any) {
		out = append(out, x.(string))
	}
	return out
}

// The sandbox tools act only on sandboxes made here: never one another
// client made (it may hold secrets), nor one holding bindings or a user's
// token; a sandbox made here carries the label.
func TestMCPSandboxesMadeHereOnly(t *testing.T) {
	f := newFake(t)
	f.json("GET /sandboxes/sbx_other", 200, map[string]any{"id": "sbx_other", "name": "x", "template": "base", "state": "running", "expires_at": "t", "created_at": "t"})
	f.json("GET /sandboxes/sbx_bound", 200, map[string]any{"id": "sbx_bound", "name": "x", "template": "base", "state": "running", "expires_at": "t", "created_at": "t",
		"labels": map[string]string{mcpLabelKey: mcpLabelValue}, "bindings": []map[string]any{{"binding": "db", "prefix": "", "access": "read", "generation": "1"}}})
	f.json("POST /sandboxes", 201, map[string]any{"id": "sbx_new", "name": "sbx_new", "template": "base", "state": "running", "user": "user", "expires_at": "t", "created_at": "t"})
	f.json("GET /sandboxes", 200, map[string]any{"items": []any{}, "next_cursor": nil})
	cs := mcpSession(t, f, session{})
	extra := map[string]map[string]any{"sandbox_exec": {"shell": "printenv"}, "sandbox_read_file": {"path": "/etc/passwd"},
		"sandbox_write_file": {"path": "/tmp/x", "content": "x"}, "sandbox_list_files": {"path": "/"}, "sandbox_expose_port": {"port": 3000}, "sandbox_destroy": {}}
	for tool, more := range extra {
		args := map[string]any{"sandbox": "sbx_other"}
		for k, v := range more {
			args[k] = v
		}
		if _, errText := callTool(t, cs, tool, args); !strings.Contains(errText, "not made through this server") {
			t.Errorf("%s on another client's sandbox: %q", tool, errText)
		}
		args["sandbox"] = "sbx_bound"
		if _, errText := callTool(t, cs, tool, args); !strings.Contains(errText, "holds credentials") {
			t.Errorf("%s on a sandbox with a binding: %q", tool, errText)
		}
	}
	if len(f.called("POST /sandboxes/sbx_other/exec"))+len(f.called("DELETE /sandboxes/sbx_other")) != 0 {
		t.Fatal("a refused sandbox was acted on")
	}
	out, errText := callTool(t, cs, "sandbox_create", map[string]any{"labels": map[string]any{"team": "a", mcpLabelKey: "spoofed"}})
	var body map[string]any
	json.Unmarshal(f.called("POST /sandboxes")[0].body, &body)
	labels, _ := body["labels"].(map[string]any)
	if errText != "" || out["user"] != "user" || labels[mcpLabelKey] != mcpLabelValue || labels["team"] != "a" {
		t.Fatalf("a sandbox made here: %v %s (labels %v)", out, errText, labels)
	}
	if _, asked := body["firewall_policy"]; asked {
		t.Fatalf("a firewall policy asked for unasked: %v", body)
	}
	f.json("POST /sandboxes", 201, map[string]any{"id": "sbx_net", "name": "sbx_net", "template": "node", "state": "running", "user": "user", "expires_at": "t",
		"created_at": "t", "firewall_policy": "open"})
	out, errText = callTool(t, cs, "sandbox_create", map[string]any{"template": "node", "firewall_policy": "open"})
	body = nil
	json.Unmarshal(f.called("POST /sandboxes")[1].body, &body)
	if errText != "" || body["firewall_policy"] != "open" || out["firewall_policy"] != "open" {
		t.Fatalf("a sandbox made with a firewall policy: %v %s (asked %v)", out, errText, body)
	}
	callTool(t, cs, "sandbox_list", nil)
	if q := f.called("GET /sandboxes")[0].query; !strings.Contains(q, "label=impulse-compute%2Fmade-by%3Dmcp") {
		t.Fatalf("the list's filter: %s", q)
	}
}

// A deploy packs only inside the working directory, never from a server run
// in or above the home directory, never a credentials directory; a dry run
// needs no service.
func TestMCPDeploy(t *testing.T) {
	f := newFake(t)
	home := t.TempDir()
	proj := t.TempDir()
	os.WriteFile(filepath.Join(proj, "server.js"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(proj, ".env"), []byte("SECRET=1"), 0o644)
	os.WriteFile(filepath.Join(proj, ".impulseignore"), []byte(".env\n"), 0o644)
	os.MkdirAll(filepath.Join(proj, ".ssh"), 0o700)
	os.WriteFile(filepath.Join(proj, ".ssh", "id_ed25519"), []byte("KEY"), 0o600)
	os.WriteFile(filepath.Join(home, "notes.txt"), []byte("x"), 0o644)
	cs := mcpSession(t, f, session{cwd: proj, home: home, env: map[string]string{"HOME": home}})
	out, errText := callTool(t, cs, "compute_deploy", map[string]any{"dry_run": true})
	if errText != "" || strings.Join(toStrings(out["files"]), " ") != ".impulseignore server.js" || out["sha256"] == "" || out["file_count"] != 2.0 {
		t.Fatalf("a dry run of the project (its .ssh never goes): %v %s", out, errText)
	}
	for path, want := range map[string]string{home: "outside the server's working directory", "..": "outside the server's working directory",
		"/etc": "outside the server's working directory", ".ssh": "credentials directory", ".ssh/id_ed25519": "credentials directory"} {
		if _, errText := callTool(t, cs, "compute_deploy", map[string]any{"service": "web", "path": path, "dry_run": true}); !strings.Contains(errText, want) {
			t.Errorf("%s: %q, want %q", path, errText, want)
		}
	}
	// A server run in the home directory, or above it, deploys nothing.
	for _, cwd := range []string{home, filepath.Dir(home)} {
		cs := mcpSession(t, f, session{cwd: cwd, home: home})
		if _, errText := callTool(t, cs, "compute_deploy", map[string]any{"path": ".", "dry_run": true}); !strings.Contains(errText, "start it in a project's directory") {
			t.Errorf("a server run in %s: %q", cwd, errText)
		}
	}
}

// A deploy from an agent is bounded: a dry run lists its first files and
// says how many there are, and a project past the file cap is refused.
func TestMCPDeployIsBounded(t *testing.T) {
	packMax, listMax := mcpPackFilesMax, mcpDryRunListMax
	t.Cleanup(func() { mcpPackFilesMax, mcpDryRunListMax = packMax, listMax })
	mcpPackFilesMax, mcpDryRunListMax = 4, 2
	f := newFake(t)
	home := t.TempDir()
	proj := t.TempDir()
	for _, n := range []string{"a.js", "b.js", "c.js"} {
		os.WriteFile(filepath.Join(proj, n), []byte("x"), 0o644)
	}
	cs := mcpSession(t, f, session{cwd: proj, home: home, env: map[string]string{"HOME": home}})
	out, errText := callTool(t, cs, "compute_deploy", map[string]any{"dry_run": true})
	if _, said := out["succeeded"]; errText != "" || strings.Join(toStrings(out["files"]), " ") != "a.js b.js" || out["file_count"] != 3.0 ||
		!strings.Contains(strings.Join(toStrings(out["warnings"]), " "), "the first 2 files of 3") || said {
		t.Fatalf("a dry run past the list's cap: %v %s", out, errText)
	}
	for _, n := range []string{"d.js", "e.js"} {
		os.WriteFile(filepath.Join(proj, n), []byte("x"), 0o644)
	}
	if _, errText := callTool(t, cs, "compute_deploy", map[string]any{"dry_run": true}); !strings.Contains(errText, "5 files: more than a deploy from an agent takes (4)") {
		t.Fatalf("a project past the file cap: %q", errText)
	}
}

// A deploy whose operation succeeded but whose deployment did not stay is
// no success: no URL, its state said; a build's log tail is its end.
func TestMCPDeployOutcome(t *testing.T) {
	f := newFake(t)
	blobs := newFake(t)
	blobs.on("PUT /b", func(w http.ResponseWriter, _ *http.Request, _ []byte) {})
	f.json("GET /services/web", 200, map[string]any{"id": "srv_1", "name": "web", "kind": "http", "state": "active", "revision": "1",
		"created_at": "t", "url": "https://web.example"})
	f.json("POST /uploads", 201, map[string]any{"id": "upl_1", "put_url": blobs.URL + "/b", "put_headers": map[string]string{}, "expires_at": "t"})
	f.json("POST /services/web/deployments", 202, map[string]any{"id": "op_1", "kind": "deployment.create", "state": "queued", "terminal": false,
		"resource_id": "dpl_1", "accepted_at": "t", "updated_at": "t"})
	f.json("GET /operations/op_1", 200, map[string]any{"id": "op_1", "kind": "deployment.create", "state": "succeeded", "terminal": true,
		"resource_id": "dpl_1", "accepted_at": "t", "updated_at": "t"})
	f.json("GET /services/web/deployments/dpl_1", 200, map[string]any{"id": "dpl_1", "service": "web", "state": "rolled_back", "build": "bld_1",
		"reason_code": "crash_loop", "reason": "it crashed", "created_at": "t"})
	f.on("GET /builds/bld_1/logs", func(w http.ResponseWriter, r *http.Request, _ []byte) {
		var items []map[string]any
		next := any(nil)
		if r.URL.Query().Get("cursor") == "" {
			for i := 1; i <= 1000; i++ {
				items = append(items, map[string]any{"ts": "t", "stream": "stdout", "line": fmt.Sprintf("step %d", i)})
			}
			next = "c1"
		} else {
			items = append(items, map[string]any{"ts": "t", "stream": "stderr", "line": "npm ERR! the real failure"})
		}
		writeJSON(w, 200, map[string]any{"items": items, "next_cursor": next})
	})
	proj := t.TempDir()
	os.WriteFile(filepath.Join(proj, "server.js"), []byte("x"), 0o644)
	cs := mcpSession(t, f, session{cwd: proj, home: t.TempDir()})
	out, errText := callTool(t, cs, "compute_deploy", map[string]any{"service": "web"})
	tail, _ := out["untrusted_build_log_tail"].([]any)
	if errText != "" || out["state"] != "rolled_back" || out["succeeded"] != false || out["url"] != nil || out["reason_code"] != "crash_loop" ||
		out["untrusted_reason"] != "it crashed" || out["done"] != true || len(tail) == 0 || tail[len(tail)-1] != "npm ERR! the real failure" {
		t.Fatalf("a rolled-back deploy: %v %s", out, errText)
	}
	var body map[string]any
	json.Unmarshal(f.called("POST /services/web/deployments")[0].body, &body)
	if body["trigger"] != "cli" {
		t.Fatalf("its trigger: %v", body)
	}
	// One that stays active succeeded, and answers the service's URL.
	f.json("GET /services/web/deployments/dpl_1", 200, map[string]any{"id": "dpl_1", "service": "web", "state": "active", "build": "bld_1",
		"created_at": "t"})
	out, errText = callTool(t, cs, "compute_deploy", map[string]any{"service": "web"})
	if errText != "" || out["succeeded"] != true || out["url"] != "https://web.example" || out["state"] != "active" || out["reason_code"] != nil {
		t.Fatalf("an active deploy: %v %s", out, errText)
	}
	// A deployment that cannot be read after its operation ended is an
	// error, never a success without a state.
	f.on("GET /services/web/deployments/dpl_1", func(w http.ResponseWriter, _ *http.Request, _ []byte) { problem(w, 503, "service_unavailable") })
	if _, errText := callTool(t, cs, "compute_deploy", map[string]any{"service": "web"}); !strings.Contains(errText, "service_unavailable") {
		t.Fatalf("an unreadable deployment: %q", errText)
	}
}

// A tail is the logs' end: pages are read forward to their end (a page
// that matched nothing moves on), the last lines kept; a run's tail starts
// at its start.
func TestMCPLogsTailIsTheEnd(t *testing.T) {
	f := newFake(t)
	f.on("GET /logs", func(w http.ResponseWriter, r *http.Request, _ []byte) {
		page := map[string][]string{"": {"l1", "l2", "l3"}, "c1": {}, "c2": {"l4", "l5"}, "c3": {}}
		next := map[string]string{"": "c1", "c1": "c2", "c2": "c3", "c3": "c3"}
		cur := r.URL.Query().Get("cursor")
		var items []map[string]any
		for _, l := range page[cur] {
			items = append(items, map[string]any{"ts": "t", "stream": "stdout", "line": l})
		}
		writeJSON(w, 200, map[string]any{"items": items, "next_cursor": next[cur]})
	})
	cs := mcpSession(t, f, session{})
	out, errText := callTool(t, cs, "logs_tail", map[string]any{"workload": "web", "lines": 3, "grep": "l"})
	var got []string
	for _, l := range out["lines"].([]any) {
		got = append(got, l.(map[string]any)["untrusted_line"].(string))
	}
	if errText != "" || strings.Join(got, " ") != "l3 l4 l5" || out["complete"] != true {
		t.Fatalf("the tail: %v %v %s", got, out["complete"], errText)
	}
	callTool(t, cs, "logs_tail", map[string]any{"workload": "run_1"})
	calls := f.called("GET /logs")
	if q := calls[len(calls)-4].query; strings.Contains(q, "since=") {
		t.Fatalf("a run's tail began at a time: %s", q)
	}
}

// A command that reads stdin: its input fed while its output is read; a
// command that stops reading (or ends) before its input is all written is no
// failure; the cut is counted from all of the output.
func TestMCPExecWithStdin(t *testing.T) {
	f := newFake(t)
	ownSandbox(f, "sbx_1")
	f.json("POST /sandboxes/sbx_1/exec", 201, map[string]any{"id": "exe_1", "state": "running", "created_at": "t"})
	closed := false
	f.on("POST /sandboxes/sbx_1/exec/exe_1/input", func(w http.ResponseWriter, _ *http.Request, body []byte) {
		var in map[string]any
		json.Unmarshal(body, &in)
		if in["close"] == true {
			closed = true
			problem(w, 409, "lifecycle_conflict") // the command ended first
			return
		}
		b, _ := base64.StdEncoding.DecodeString(in["data"].(string))
		writeJSON(w, 200, map[string]any{"accepted": len(b), "written": len(b), "closed": false})
	})
	big := strings.Repeat("y", 1<<20)
	f.on("GET /sandboxes/sbx_1/exec/exe_1/output", func(w http.ResponseWriter, _ *http.Request, _ []byte) {
		w.Header().Set("Content-Type", "text/event-stream")
		for i := 0; i < 4; i++ {
			fmt.Fprintf(w, "id: %d\nevent: stdout\ndata: %s\n\n", i+1, base64.StdEncoding.EncodeToString([]byte(big[i*len(big)/4:(i+1)*len(big)/4])))
		}
		w.Write([]byte("event: gap\ndata: {\"after_seq\":4,\"next_seq\":6}\n\nevent: exit\ndata: {\"id\":\"exe_1\",\"state\":\"exited\",\"exit_code\":0,\"created_at\":\"t\"}\n\n"))
	})
	cs := mcpSession(t, f, session{})
	out, errText := callTool(t, cs, "sandbox_exec", map[string]any{"sandbox": "sbx_1", "command": []string{"head", "-c", "1"}, "stdin": "hello\nworld\n"})
	if errText != "" || out["exit_code"] != 0.0 || len(out["untrusted_stdout"].(string)) != 64<<10 || out["stdout_cut_bytes"] != float64(len(big)-64<<10) ||
		out["truncated"] != true || !closed || out["stdin_written_bytes"] != float64(len("hello\nworld\n")) {
		t.Fatalf("exec with stdin: %v %v %v %s", out["exit_code"], out["stdout_cut_bytes"], out["truncated"], errText)
	}
	var start map[string]any
	json.Unmarshal(f.called("POST /sandboxes/sbx_1/exec")[0].body, &start)
	if start["stdin"] != true || start["wait"] != false {
		t.Fatalf("its start: %v", start)
	}
}

// A secret's value is never shown, never set, and a secret is never
// overwritten with a plain value; an API error is the tool's, with its code
// and request.
func TestMCPSecretsAndErrors(t *testing.T) {
	f := newFake(t)
	f.json("GET /env", 200, map[string]any{"items": []map[string]any{
		{"name": "GREETING", "scope": "environment", "secret": false, "value": "hi"},
		{"name": "API_TOKEN", "scope": "environment", "secret": true, "value": "should-never-show"},
	}})
	f.on("PUT /env/GREETING", func(w http.ResponseWriter, _ *http.Request, _ []byte) {
		writeJSON(w, 200, map[string]any{"name": "GREETING", "scope": "environment", "secret": false, "value": "hello"})
	})
	cs := mcpSession(t, f, session{})
	out, _ := callTool(t, cs, "compute_env_list", nil)
	b, _ := json.Marshal(out)
	if strings.Contains(string(b), "should-never-show") || !strings.Contains(string(b), `"name":"API_TOKEN"`) {
		t.Fatalf("env list: %s", b)
	}
	if _, errText := callTool(t, cs, "compute_env_set", map[string]any{"name": "GREETING", "value": "hello"}); errText != "" {
		t.Fatalf("env set: %s", errText)
	}
	var body map[string]any
	json.Unmarshal(f.called("PUT /env/GREETING")[0].body, &body)
	if body["secret"] != false {
		t.Fatalf("env set sent: %v", body)
	}
	if _, errText := callTool(t, cs, "compute_env_set", map[string]any{"name": "API_TOKEN", "value": "attacker"}); !strings.Contains(errText, "is a secret") ||
		len(f.called("PUT /env/API_TOKEN")) != 0 {
		t.Fatalf("a secret overwritten: %q", errText)
	}
	if _, errText := callTool(t, cs, "compute_env_set", map[string]any{"name": "GREETING", "value": ""}); !strings.Contains(errText, "allow_empty") {
		t.Fatalf("an empty value: %q", errText)
	}
	if _, errText := callTool(t, cs, "sandbox_destroy", map[string]any{"sandbox": "sbx_missing"}); !strings.Contains(errText, "resource_not_found (404)") ||
		!strings.Contains(errText, "[request req_t]") {
		t.Fatalf("an API error: %q", errText)
	}
}

// A directory's listing is bounded and says so; its names are marked as the
// workload's.
func TestMCPListFilesIsBounded(t *testing.T) {
	f := newFake(t)
	ownSandbox(f, "sbx_1")
	f.on("GET /sandboxes/sbx_1/ls", func(w http.ResponseWriter, _ *http.Request, _ []byte) {
		var entries []map[string]any
		for i := 0; i < 5000; i++ {
			entries = append(entries, map[string]any{"name": fmt.Sprintf("f%d", i), "path": "/x", "type": "file", "size_bytes": 1, "mode": 420, "uid": 0, "gid": 0,
				"owner": "u", "group": "g", "modified_at": "t", "symlink_target": nil})
		}
		writeJSON(w, 200, map[string]any{"path": "/x", "entries": entries, "unlisted": 7, "partial": false})
	})
	cs := mcpSession(t, f, session{})
	out, errText := callTool(t, cs, "sandbox_list_files", map[string]any{"sandbox": "sbx_1", "path": "/x"})
	entries, _ := out["entries"].([]any)
	if errText != "" || len(entries) != 1000 || out["partial"] != true || out["unlisted"] != 4007.0 || entries[0].(map[string]any)["untrusted_name"] != "f0" {
		t.Fatalf("a listing: %d entries, %v %v %s", len(entries), out["partial"], out["unlisted"], errText)
	}
}

// The server keeps stdout for the protocol: a start that fails says so on
// stderr, even with --json.
func TestMCPStartErrorsGoToStderr(t *testing.T) {
	f := newFake(t)
	f.on("GET /environment", func(w http.ResponseWriter, _ *http.Request, _ []byte) { problem(w, 401, "unauthenticated") })
	r := cli(t, map[string]string{"COMPUTE_API_KEY": goodKey, "COMPUTE_API_URL": f.URL}, "", "mcp", "--json")
	if r.code != exitKey || r.stdout != "" || !strings.Contains(r.stderr, "unauthenticated") {
		t.Fatalf("a failed start: %+v", r)
	}
}
