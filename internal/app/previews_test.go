package app

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

// testPreview is a pull request's preview as the API answers it.
func testPreview(n int, state string, url, reason any) map[string]any {
	p := map[string]any{"pull_request": n, "author": "octocat", "branch": "feature", "commit_sha": strings.Repeat("c", 40), "state": state,
		"reason": reason, "expires_at": "2026-11-25T00:00:00Z"}
	if url != nil {
		p["url"], p["service"] = url, "web-pr-12"
	}
	return p
}

// previews list reads every page and shows each pull request's state, its
// URL or why it has none; previews remove removes one, keyed, and waits
// for its operation.
func TestPreviews(t *testing.T) {
	f := newFake(t)
	env := map[string]string{"COMPUTE_API_KEY": goodKey, "COMPUTE_API_URL": f.URL}
	pages := 0
	f.on("GET /services/web/previews", func(w http.ResponseWriter, r *http.Request, _ []byte) {
		pages++
		if r.URL.Query().Get("cursor") == "" {
			writeJSON(w, 200, map[string]any{"items": []any{testPreview(12, "active", "https://web-pr-12-k3v9q2xa--acme.app.test", nil)},
				"next_cursor": "next-page"})
			return
		}
		writeJSON(w, 200, map[string]any{"items": []any{testPreview(13, "refused", nil, "its author cannot write to the repository")},
			"next_cursor": nil})
	})
	r := cli(t, env, "", "previews", "list", "web")
	if r.code != 0 || pages != 2 || !strings.Contains(r.stdout, "#12") || !strings.Contains(r.stdout, "https://web-pr-12-k3v9q2xa--acme.app.test") ||
		!strings.Contains(r.stdout, "#13") || !strings.Contains(r.stdout, "its author cannot write to the repository") {
		t.Fatalf("list: %+v", r)
	}
	f.json("GET /services/api/previews", 200, map[string]any{"items": []any{}, "next_cursor": nil})
	if r := cli(t, env, "", "previews", "list", "api"); r.code != 0 || !strings.Contains(r.stdout, "services source api shows whether they are") {
		t.Fatalf("none: %+v", r)
	}
	f.json("DELETE /services/web/previews/12", 202, map[string]any{"id": "op_1", "kind": "service.delete", "state": "queued", "terminal": false,
		"resource_id": "srv_1", "accepted_at": "t", "updated_at": "t"})
	f.json("GET /operations/op_1", 200, map[string]any{"id": "op_1", "kind": "service.delete", "state": "succeeded", "terminal": true,
		"resource_id": "srv_1", "accepted_at": "t", "updated_at": "t"})
	r = cli(t, env, "", "previews", "remove", "web", "12")
	if r.code != 0 || !strings.Contains(r.stdout, "Removed web's preview of pull request #12") {
		t.Fatalf("remove: %+v", r)
	}
	if c := f.called("DELETE /services/web/previews/12"); len(c) != 1 || c[0].idem == "" {
		t.Fatalf("its request: %+v", c)
	}
	for _, args := range [][]string{{"previews", "remove", "web"}, {"previews", "remove", "web", "pr-12"}, {"previews", "list"}} {
		if r := cli(t, env, "", args...); r.code != 2 {
			t.Errorf("%v: %+v", args, r)
		}
	}
}

// services source --previews on alone turns previews on for the GitHub
// source as it is (its revision as If-Match); a remote's source takes none.
func TestSourcePreviews(t *testing.T) {
	f := newFake(t)
	env := map[string]string{"COMPUTE_API_KEY": goodKey, "COMPUTE_API_URL": f.URL}
	f.json("GET /services/web/source", 200, map[string]any{"type": "github", "branch": "trunk", "root": "apps/web", "builder": "node",
		"repository": "acme/web", "auto_deploy": false, "remote_url": nil, "last_deployed_commit": nil, "revision": "4", "previews": false,
		"preview_bots": false})
	var sent map[string]any
	var ifMatch string
	f.on("PUT /services/web/source", func(w http.ResponseWriter, r *http.Request, body []byte) {
		sent, ifMatch = nil, r.Header.Get("If-Match")
		json.Unmarshal(body, &sent)
		writeJSON(w, 200, map[string]any{"type": "github", "branch": "trunk", "root": "apps/web", "builder": "node", "repository": "acme/web",
			"auto_deploy": false, "remote_url": nil, "last_deployed_commit": nil, "revision": "5", "previews": true, "preview_bots": true})
	})
	r := cli(t, env, "", "services", "source", "web", "--previews", "on", "--preview-bots", "on")
	if r.code != 0 || !strings.Contains(r.stdout, "previews: on, bots' pull requests too") {
		t.Fatalf("previews on: %+v", r)
	}
	if sent["type"] != "github" || sent["repository"] != "acme/web" || sent["branch"] != "trunk" || sent["root"] != "apps/web" ||
		sent["builder"] != "node" || sent["auto_deploy"] != false || sent["previews"] != true || sent["preview_bots"] != true ||
		ifMatch != "4" && ifMatch != `"4"` {
		t.Fatalf("what was sent: %v (If-Match %q)", sent, ifMatch)
	}
	for _, args := range [][]string{
		{"services", "source", "web", "--push", "--previews", "on"},
		{"services", "source", "web", "--previews", "yes"},
	} {
		if r := cli(t, env, "", args...); r.code != 2 {
			t.Errorf("%v: %+v", args, r)
		}
	}
	f.json("GET /services/api/source", 200, map[string]any{"type": "git_push", "branch": "main", "root": ".", "builder": "auto",
		"repository": nil, "auto_deploy": nil, "remote_url": "https://x/git/env/api.git", "last_deployed_commit": nil, "revision": "1"})
	if r := cli(t, env, "", "services", "source", "api", "--previews", "on"); r.code != 2 || !strings.Contains(r.stderr, "GitHub source's") {
		t.Fatalf("a remote's source: %+v", r)
	}
}

// secrets set --previews on marks a secret for pull requests' previews
// (absent: as it is); a variable's own scope may be @previews; tracing
// --previews on traces previews too, and says so.
func TestPreviewMarks(t *testing.T) {
	f := newFake(t)
	f.on("PUT /env/API_TOKEN", func(w http.ResponseWriter, r *http.Request, _ []byte) {
		writeJSON(w, 200, map[string]any{"name": "API_TOKEN", "scope": or(r.URL.Query().Get("scope"), "environment"), "secret": true, "value": nil,
			"previews": true})
	})
	env := map[string]string{"COMPUTE_API_KEY": goodKey, "COMPUTE_API_URL": f.URL}
	if r := cli(t, env, "s3cret-value\n", "secrets", "set", "API_TOKEN", "--previews", "on"); r.code != 0 {
		t.Fatalf("marked: %+v", r)
	}
	if r := cli(t, env, "s3cret-value\n", "secrets", "set", "API_TOKEN", "--scope", "@previews"); r.code != 0 {
		t.Fatalf("the previews' own: %+v", r)
	}
	calls := f.called("PUT /env/API_TOKEN")
	var first, second map[string]any
	json.Unmarshal(calls[0].body, &first)
	json.Unmarshal(calls[1].body, &second)
	if first["previews"] != true || second["previews"] != nil || calls[1].query != "scope=%40previews" {
		t.Fatalf("their requests: %s, %s %s", calls[0].body, calls[1].body, calls[1].query)
	}
	if r := cli(t, env, "x\n", "secrets", "set", "API_TOKEN", "--previews", "yes"); r.code != 2 {
		t.Fatalf("--previews yes: %+v", r)
	}
	if r := cli(t, env, "x\n", "env", "set", "LOG_LEVEL", "--previews", "on"); r.code != 2 {
		t.Fatalf("a plain variable's mark: %+v", r)
	}

	f.on("PUT /observability/tracing", func(w http.ResponseWriter, _ *http.Request, _ []byte) {
		writeJSON(w, 200, map[string]any{"enabled": true, "sample_ratio": 1, "previews": true, "export": nil, "state": map[string]any{"status": "on",
			"effective_sample_ratio": 1, "units_kept": 0, "units_limit": nil, "resets_at": "2026-11-19T00:00:00Z", "awaiting_restart": 0}})
	})
	r := cli(t, env, "", "tracing", "--previews", "on")
	if puts := f.called("PUT /observability/tracing"); r.code != 0 || len(puts) != 1 || string(puts[0].body) != `{"previews":true}` ||
		!strings.Contains(r.stdout, "pull requests' previews: traced") {
		t.Fatalf("tracing --previews on: %+v %+v", r, puts)
	}
	if r := cli(t, env, "", "tracing", "--previews", "maybe"); r.code != 2 {
		t.Fatalf("--previews maybe: %+v", r)
	}
}
