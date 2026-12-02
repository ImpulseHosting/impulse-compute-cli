package app

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// C6-06: the GitHub App's commands.

// github link prints the link once made, with an Idempotency-Key; the
// installations and the repositories (every page) are listed; unbind takes
// an installation's ID alone.
func TestGitHubCommands(t *testing.T) {
	f, env := loggedIn(t)
	f.json("POST /github/install-link", 201, map[string]any{"url": "https://api.test/compute/v1/github/install?t=abc", "expires_at": "2026-11-12T18:10:00Z"})
	r := cli(t, env, "", "github", "link")
	if r.code != 0 || !strings.Contains(r.stdout, "https://api.test/compute/v1/github/install?t=abc") || !strings.Contains(r.stdout, "2026-11-12T18:10:00Z") {
		t.Fatalf("github link: %+v", r)
	}
	if c := f.called("POST /github/install-link"); len(c) != 1 || c[0].idem == "" {
		t.Fatalf("the link's request: %+v", c)
	}

	f.json("GET /github/installations", 200, map[string]any{"items": []any{
		map[string]any{"installation_id": 77, "account": "acme", "repository_selection": "selected", "suspended": false},
		map[string]any{"installation_id": 78, "account": "beta", "repository_selection": "all", "suspended": true}}})
	r = cli(t, env, "", "github", "installations")
	if r.code != 0 || !strings.Contains(r.stdout, "77") || !strings.Contains(r.stdout, "acme") || !strings.Contains(r.stdout, "suspended") {
		t.Fatalf("github installations: %+v", r)
	}

	f.on("GET /github/repositories", func(w http.ResponseWriter, q *http.Request, _ []byte) {
		if q.URL.Query().Get("cursor") == "" {
			writeJSON(w, 200, map[string]any{"items": []any{map[string]any{"full_name": "acme/web", "default_branch": "main", "private": true}},
				"next_cursor": "c2"})
			return
		}
		writeJSON(w, 200, map[string]any{"items": []any{map[string]any{"full_name": "beta/api", "default_branch": "trunk", "private": false}},
			"next_cursor": nil})
	})
	r = cli(t, env, "", "--json", "github", "repos")
	var repos struct {
		Items []map[string]any `json:"items"`
	}
	if r.code != 0 || json.Unmarshal([]byte(r.stdout), &repos) != nil || len(repos.Items) != 2 || repos.Items[1]["full_name"] != "beta/api" {
		t.Fatalf("github repos: %+v", r)
	}

	f.on("DELETE /github/installations/77", func(w http.ResponseWriter, _ *http.Request, _ []byte) { w.WriteHeader(204) })
	if r := cli(t, env, "", "github", "unbind", "77"); r.code != 0 || !strings.Contains(r.stdout, "Unbound installation 77") {
		t.Fatalf("github unbind: %+v", r)
	}
	if c := f.called("DELETE /github/installations/77"); len(c) != 1 || c[0].idem == "" {
		t.Fatalf("the unbinding's request: %+v", c)
	}
	for _, args := range [][]string{{"github", "unbind"}, {"github", "unbind", "acme"}, {"github", "link", "x"}, {"github"}, {"github", "nope"}} {
		if r := cli(t, env, "", args...); r.code != 2 {
			t.Errorf("%v: %+v", args, r)
		}
	}
}

// services source shows a service's source, connects it to GitHub or to
// the Impulse remote, and refuses flags that belong to neither.
func TestServicesSource(t *testing.T) {
	f, env := loggedIn(t)
	if r := cli(t, env, "", "services", "source", "web"); r.code != 0 || !strings.Contains(r.stdout, "no source set") {
		t.Fatalf("the source: %+v", r)
	}
	var sent map[string]any
	f.on("PUT /services/web/source", func(w http.ResponseWriter, _ *http.Request, body []byte) {
		sent = nil // each request's own
		json.Unmarshal(body, &sent)
		writeJSON(w, 200, map[string]any{"type": "github", "branch": "trunk", "root": "apps/web", "builder": "auto", "repository": "acme/web",
			"auto_deploy": false, "remote_url": nil, "last_deployed_commit": nil, "revision": "1"})
	})
	r := cli(t, env, "", "services", "source", "web", "--github", "acme/web", "--root", "apps/web", "--no-auto-deploy")
	if r.code != 0 || !strings.Contains(r.stdout, "deploys from GitHub: acme/web, branch trunk") || !strings.Contains(r.stdout, "auto-deploy off") {
		t.Fatalf("a GitHub source: %+v", r)
	}
	if sent["type"] != "github" || sent["repository"] != "acme/web" || sent["root"] != "apps/web" || sent["auto_deploy"] != false ||
		sent["branch"] != nil {
		t.Fatalf("what was sent: %v", sent)
	}
	if c := f.called("PUT /services/web/source"); len(c) != 1 || c[0].idem == "" {
		t.Fatalf("the source's request: %+v", c)
	}
	if r := cli(t, env, "", "services", "source", "web", "--push", "--branch", "release"); r.code != 0 || sent["type"] != "git_push" ||
		sent["branch"] != "release" || sent["repository"] != nil {
		t.Fatalf("back to the remote: %+v %v", r, sent)
	}
	for _, args := range [][]string{
		{"services", "source", "web", "--github", "acme/web", "--push"},
		{"services", "source", "web", "--push", "--no-auto-deploy"},
		{"services", "source", "web", "--branch", "main"},
		{"services", "source"},
	} {
		if r := cli(t, env, "", args...); r.code != 2 {
			t.Errorf("%v: %+v", args, r)
		}
	}
}

// deploy --git deploys a branch or a commit of the service's git source:
// nothing packed or uploaded, the deployment asked for with the ref alone
// and followed as any is; an upload's options and a path are refused with
// it.
func TestDeployAGitRef(t *testing.T) {
	f := newFake(t)
	commit := strings.Repeat("c", 40)
	f.json("POST /services/web/deployments", 202, map[string]any{"id": "op_1", "kind": "deployment.create", "state": "queued", "terminal": false,
		"resource_id": "dpl_1", "accepted_at": "t", "updated_at": "t"})
	f.on("GET /services/web/deployments/dpl_1", func(w http.ResponseWriter, _ *http.Request, _ []byte) {
		writeJSON(w, 200, map[string]any{"id": "dpl_1", "service": "web", "state": "active", "build": "bld_1", "created_at": "t",
			"git": map[string]any{"commit_sha": commit, "ref": "refs/heads/main", "message": "Fix it", "author": "Ada", "repository": "acme/web"}})
	})
	f.on("GET /builds/bld_1/logs", func(w http.ResponseWriter, _ *http.Request, _ []byte) {
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "event: end\ndata: {\"outcome\":\"succeeded\"}\n\n")
	})
	f.json("GET /operations/op_1", 200, map[string]any{"id": "op_1", "kind": "deployment.create", "state": "succeeded", "terminal": true,
		"resource_id": "dpl_1", "accepted_at": "t", "updated_at": "t"})
	f.json("GET /services/web", 200, map[string]any{"id": "srv_1", "name": "web", "kind": "http", "state": "active", "revision": "1",
		"created_at": "t", "url": "https://web--first.app.example"})
	env := map[string]string{"COMPUTE_API_KEY": goodKey, "COMPUTE_API_URL": f.URL, "HOME": t.TempDir()}
	r := cli(t, env, "", "deploy", "--service", "web", "--git", "main", "--message", "from main")
	if r.code != 0 || !strings.Contains(r.stderr, "Deploying web at "+commit[:12]+" as dpl_1") {
		t.Fatalf("a deploy of main: %+v", r)
	}
	d := f.called("POST /services/web/deployments")
	var body struct {
		Source  map[string]any `json:"source"`
		Trigger string         `json:"trigger"`
		Message string         `json:"message"`
	}
	if len(d) != 1 || json.Unmarshal(d[0].body, &body) != nil || fmt.Sprint(body.Source) != "map[git:map[ref:main]]" || body.Trigger != "cli" ||
		body.Message != "from main" || d[0].idem == "" {
		t.Fatalf("the deployment's request: %s", d[0].body)
	}
	if n := len(f.called("POST /uploads")); n != 0 {
		t.Fatalf("%d uploads for a git deploy", n)
	}
	for _, args := range [][]string{
		{"deploy", ".", "--service", "web", "--git", "main"},
		{"deploy", "--service", "web", "--git", "main", "--root", "app"},
		{"deploy", "--service", "web", "--git", "main", "--builder", "node"},
		{"deploy", "--service", "web", "--git", "main", "--dockerfile", "Dockerfile.prod"},
		{"deploy", "--service", "web", "--git", "main", "--create"},
		{"deploy", "--service", "web", "--git", "main", "--dry-run"},
		{"deploy", "--git", "main"},
	} {
		if r := cli(t, env, "", args...); r.code != exitUsage {
			t.Errorf("%v: %+v", args, r)
		}
	}
	if n := len(f.called("POST /services/web/deployments")); n != 1 {
		t.Fatalf("%d deployments after the refusals", n)
	}
}
