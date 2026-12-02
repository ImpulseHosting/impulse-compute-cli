package app

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

// testAlert is an alert as the API answers it.
func testAlert(id, kind, subject, level, threshold, state string) map[string]any {
	return map[string]any{"id": id, "kind": kind, "subject": subject, "period": "2026-11", "level": level, "threshold": threshold,
		"revision": 1, "fields": map[string]any{}, "state": state, "opened_at": "2026-11-18T10:00:00Z", "changed_at": "2026-11-18T10:00:00Z",
		"resolved_at": nil, "resolution": nil}
}

// testWebhook is a webhook as the API answers it.
func testWebhook(state string, extra map[string]any) map[string]any {
	w := map[string]any{"id": "whk_1", "url": "https://hooks.example.com/x?t=1", "url_host": "https://hooks.example.com", "state": state,
		"paused_reason": nil, "kinds": []string{}, "min_level": "warning", "verified_at": nil, "last_success_at": nil, "last_failure_at": nil,
		"last_failure": nil, "deliveries_waiting": 0, "url_changing_to": nil, "secret_rotation": map[string]any{"staged": false, "rotated_at": nil},
		"revision": "1", "created_at": "2026-11-18T10:00:00Z"}
	for k, v := range extra {
		w[k] = v
	}
	return w
}

// alerts list reads every page (open ones, or all), and says where the
// feed's new events begin; alerts events reads the feed from a cursor and
// says where the next read starts.
func TestAlerts(t *testing.T) {
	f := newFake(t)
	env := map[string]string{"COMPUTE_API_KEY": goodKey, "COMPUTE_API_URL": f.URL}
	var states []string
	f.on("GET /alerts", func(w http.ResponseWriter, r *http.Request, _ []byte) {
		states = append(states, r.URL.Query().Get("state"))
		if r.URL.Query().Get("cursor") == "" {
			writeJSON(w, 200, map[string]any{"items": []any{testAlert("alr_2", "usage", "build_minutes_month", "critical", "100", "open")},
				"next_cursor": "page-2", "feed_cursor": "head-1"})
			return
		}
		writeJSON(w, 200, map[string]any{"items": []any{testAlert("alr_1", "refused", "wake:concurrent_vcpu", "critical", "refused", "open")},
			"next_cursor": nil, "feed_cursor": "head-2"})
	})
	r := cli(t, env, "", "alerts", "list")
	if r.code != 0 || !strings.Contains(r.stdout, "build_minutes_month") || !strings.Contains(r.stdout, "wake:concurrent_vcpu") ||
		!strings.Contains(r.stderr, "alerts events --follow --after head-1") || states[0] != "open" {
		t.Fatalf("list: %+v %v", r, states)
	}
	if r := cli(t, env, "", "alerts", "list", "--all"); r.code != 0 || states[len(states)-1] != "" || !strings.Contains(r.stdout, "STATE") {
		t.Fatalf("list --all: %+v %v", r, states)
	}
	f.json("GET /alert-events", 200, map[string]any{"items": []any{map[string]any{"version": 1, "id": "aev_1", "type": "alert.opened",
		"at": "2026-11-18T10:00:00Z", "backfill": false, "environment": map[string]any{"id": "env_1", "handle": "acme"},
		"summary": "Build minutes passed 100% of the plan's."}}, "next_cursor": "after-1"})
	r = cli(t, env, "", "alerts", "events", "--after", "head-1")
	if r.code != 0 || !strings.Contains(r.stdout, "Build minutes passed 100%") || !strings.Contains(r.stderr, "--after after-1") {
		t.Fatalf("events: %+v", r)
	}
	if c := f.called("GET /alert-events"); len(c) != 1 || !strings.Contains(c[0].query, "after=head-1") {
		t.Fatalf("its request: %+v", c)
	}
	r = cli(t, env, "", "alerts", "events", "--after", "head-1", "--json")
	var page map[string]any
	if r.code != 0 || json.Unmarshal([]byte(r.stdout), &page) != nil || page["next_cursor"] != "after-1" || len(page["items"].([]any)) != 1 {
		t.Fatalf("events --json: %+v", r)
	}
	for _, args := range [][]string{{"alerts", "list", "x"}, {"alerts", "events", "x"}, {"alerts", "nope"}} {
		if r := cli(t, env, "", args...); r.code != 2 {
			t.Errorf("%v: %+v", args, r)
		}
	}
}

// alerts webhook add prints the secret once and the verify command; the
// others call their routes, keyed, and say what follows.
func TestAlertWebhooks(t *testing.T) {
	f := newFake(t)
	env := map[string]string{"COMPUTE_API_KEY": goodKey, "COMPUTE_API_URL": f.URL}
	var added map[string]any
	f.on("POST /alerts/webhooks", func(w http.ResponseWriter, _ *http.Request, body []byte) {
		json.Unmarshal(body, &added)
		writeJSON(w, 201, testWebhook("pending_verification", map[string]any{"secret": "whsec_c2VjcmV0LXNlY3JldC1zZWNyZXQtc2VjcmV0"}))
	})
	r := cli(t, env, "", "alerts", "webhook", "add", "https://hooks.example.com/x?t=1", "--kinds", "usage,refused", "--min-level", "critical")
	if r.code != 0 || !strings.Contains(r.stdout, "whsec_c2VjcmV0LXNlY3JldC1zZWNyZXQtc2VjcmV0") || !strings.Contains(r.stdout, "shown this once") ||
		!strings.Contains(r.stdout, "alerts webhook verify whk_1") {
		t.Fatalf("add: %+v", r)
	}
	if added["url"] != "https://hooks.example.com/x?t=1" || added["min_level"] != "critical" || len(added["kinds"].([]any)) != 2 {
		t.Fatalf("its body: %v", added)
	}
	if c := f.called("POST /alerts/webhooks"); len(c) != 1 || c[0].idem == "" {
		t.Fatalf("its request: %+v", c)
	}
	f.json("GET /alerts/webhooks", 200, map[string]any{"items": []any{testWebhook("paused", map[string]any{"paused_reason": "gone",
		"kinds": []string{"usage"}, "deliveries_waiting": 3})}})
	if r := cli(t, env, "", "alerts", "webhook", "list"); r.code != 0 || !strings.Contains(r.stdout, "paused (gone)") ||
		!strings.Contains(r.stdout, "usage ≥ warning") || !strings.Contains(r.stdout, "https://hooks.example.com/x?t=1") {
		t.Fatalf("list: %+v", r)
	}
	f.json("POST /alerts/webhooks/whk_1/verify", 200, testWebhook("active", nil))
	if r := cli(t, env, "", "alerts", "webhook", "verify", "whk_1"); r.code != 0 || !strings.Contains(r.stdout, "Verified: whk_1 is active") {
		t.Fatalf("verify: %+v", r)
	}
	// One its owner paused stays paused, and says so.
	f.json("POST /alerts/webhooks/whk_1/verify", 200, testWebhook("paused", map[string]any{"paused_reason": "owner",
		"verified_at": "2026-11-18T10:05:00Z"}))
	if r := cli(t, env, "", "alerts", "webhook", "verify", "whk_1"); r.code != 0 || !strings.Contains(r.stdout, "stays paused") {
		t.Fatalf("verify a paused one: %+v", r)
	}
	var changes []map[string]any
	f.on("PATCH /alerts/webhooks/whk_1", func(w http.ResponseWriter, _ *http.Request, body []byte) {
		var m map[string]any
		json.Unmarshal(body, &m)
		changes = append(changes, m)
		extra := map[string]any{}
		if _, ok := m["url"]; ok {
			extra["url_changing_to"] = "https://new.example.com"
		}
		writeJSON(w, 200, testWebhook("active", extra))
	})
	if r := cli(t, env, "", "alerts", "webhook", "set-url", "whk_1", "https://new.example.com/y"); r.code != 0 ||
		!strings.Contains(r.stdout, "keeps its URL until the new one echoes its challenge") {
		t.Fatalf("set-url: %+v", r)
	}
	cli(t, env, "", "alerts", "webhook", "pause", "whk_1")
	cli(t, env, "", "alerts", "webhook", "resume", "whk_1")
	if len(changes) != 3 || changes[0]["url"] != "https://new.example.com/y" || changes[1]["paused"] != true || changes[2]["paused"] != false {
		t.Fatalf("its changes: %v", changes)
	}
	// Its own URL again, verified: no change waits.
	f.json("PATCH /alerts/webhooks/whk_1", 200, testWebhook("active", map[string]any{"verified_at": "2026-11-18T10:05:00Z"}))
	if r := cli(t, env, "", "alerts", "webhook", "set-url", "whk_1", "https://hooks.example.com/x?t=1"); r.code != 0 ||
		!strings.Contains(r.stdout, "keeps the URL it has") {
		t.Fatalf("set-url, its own: %+v", r)
	}
	f.json("POST /alerts/webhooks/whk_1/rotate", 200, testWebhook("active", map[string]any{"secret": "whsec_bmV3LW5ldy1uZXctbmV3LW5ldy1uZXctbmV3",
		"secret_rotation": map[string]any{"staged": true, "rotated_at": "2026-11-18T11:00:00Z"}}))
	if r := cli(t, env, "", "alerts", "webhook", "rotate", "whk_1"); r.code != 0 || !strings.Contains(r.stdout, "whsec_bmV3LW5ldy1uZXctbmV3LW5ldy1uZXctbmV3") ||
		!strings.Contains(r.stdout, "alerts webhook activate whk_1") {
		t.Fatalf("rotate: %+v", r)
	}
	f.json("POST /alerts/webhooks/whk_1/activate-secret", 200, testWebhook("active", nil))
	if r := cli(t, env, "", "alerts", "webhook", "activate", "whk_1"); r.code != 0 || !strings.Contains(r.stdout, "the old one signs nothing more") {
		t.Fatalf("activate: %+v", r)
	}
	f.json("POST /alerts/webhooks/whk_1/test", 200, map[string]any{"outcome": "delivered", "status": 200, "detail": "answered 200"})
	if r := cli(t, env, "", "alerts", "webhook", "test", "whk_1"); r.code != 0 || !strings.Contains(r.stdout, "Delivered (answered 200)") {
		t.Fatalf("test: %+v", r)
	}
	f.json("POST /alerts/webhooks/whk_1/test", 200, map[string]any{"outcome": "failed", "status": nil, "detail": "no answer within 5s"})
	if r := cli(t, env, "", "alerts", "webhook", "test", "whk_1"); r.code == 0 || !strings.Contains(r.stderr, "no answer within 5s") {
		t.Fatalf("a failed test: %+v", r)
	}
	// Under --json too: the answer on stdout, and the exit code.
	r = cli(t, env, "", "alerts", "webhook", "test", "whk_1", "--json")
	var out map[string]any
	if r.code != 1 || json.NewDecoder(strings.NewReader(r.stdout)).Decode(&out) != nil || out["outcome"] != "failed" ||
		!strings.Contains(r.stdout, `"event":"error"`) {
		t.Fatalf("a failed test, --json: %+v", r)
	}
	f.json("DELETE /alerts/webhooks/whk_1", 204, nil)
	if r := cli(t, env, "", "alerts", "webhook", "remove", "whk_1"); r.code != 0 || !strings.Contains(r.stdout, "Removed the webhook whk_1") {
		t.Fatalf("remove: %+v", r)
	}
	r = cli(t, env, "", "alerts", "webhook", "remove", "whk_1", "--json")
	if r.code != 0 || json.Unmarshal([]byte(r.stdout), &out) != nil || out["removed"] != "whk_1" {
		t.Fatalf("remove --json: %+v", r)
	}
	for _, args := range [][]string{{"alerts", "webhook", "add"}, {"alerts", "webhook", "verify"}, {"alerts", "webhook", "set-url", "whk_1"},
		{"alerts", "webhook", "nope"}} {
		if r := cli(t, env, "", args...); r.code != 2 {
			t.Errorf("%v: %+v", args, r)
		}
	}
}

// A list with nothing in it is [] in JSON, never null: a script reads its
// length.
func TestEmptyListsAreEmptyInJSON(t *testing.T) {
	f := newFake(t)
	env := map[string]string{"COMPUTE_API_KEY": goodKey, "COMPUTE_API_URL": f.URL}
	empty := map[string]any{"items": []any{}, "next_cursor": nil}
	f.json("GET /services", 200, empty)
	f.json("GET /domains", 200, empty)
	f.json("GET /services/web/previews", 200, empty)
	f.json("GET /env", 200, map[string]any{"items": []any{}})
	f.json("GET /github/installations", 200, empty)
	f.json("GET /alerts", 200, map[string]any{"items": []any{}, "next_cursor": nil, "feed_cursor": "head"})
	for _, args := range [][]string{{"services", "list"}, {"domains", "list"}, {"previews", "list", "web"}, {"env", "list"},
		{"secrets", "list"}, {"github", "installations"}, {"alerts", "list"}} {
		r := cli(t, env, "", append(args, "--json")...)
		var out map[string]any
		if r.code != 0 || json.Unmarshal([]byte(r.stdout), &out) != nil {
			t.Fatalf("%v: %+v", args, r)
		}
		if items, ok := out["items"].([]any); !ok || len(items) != 0 {
			t.Errorf("%v: items %v", args, out["items"])
		}
	}
}
