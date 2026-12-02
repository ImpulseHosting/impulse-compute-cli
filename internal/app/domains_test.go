package app

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"
)

// testDomain is a domain as the API answers it, in state with reason (nil:
// none).
func testDomain(state string, reason map[string]any) map[string]any {
	return map[string]any{"id": "dom_1", "hostname": "app.example.com", "service": map[string]any{"id": "srv_1", "name": "web"},
		"state": state, "reason": reason, "proxied": false, "certificate": nil, "renewal": nil, "revision": "3",
		"created_at": "2026-11-14T00:00:00Z", "updated_at": "2026-11-14T00:00:00Z", "checked_at": nil, "verified_at": nil,
		"records": []map[string]any{
			{"type": "CNAME", "name": "app.example.com", "value": "acme.app.impulse.run", "seen": "unknown"},
			{"type": "TXT", "name": "_impulse-challenge.app.example.com", "value": "impulse-domain=abc123", "seen": "unknown"},
		}}
}

var txtMissing = map[string]any{"code": "txt_missing", "message": "Its TXT record isn't seen yet: add it as shown, and keep it."}

// states answers a domain's reads with each of states in turn, the last
// one from then on.
func states(f *fakeAPI, route string, states ...map[string]any) {
	var mu sync.Mutex
	f.on(route, func(w http.ResponseWriter, _ *http.Request, _ []byte) {
		mu.Lock()
		d := states[0]
		if len(states) > 1 {
			states = states[1:]
		}
		mu.Unlock()
		writeJSON(w, 200, d)
	})
}

func TestDomainsAdd(t *testing.T) {
	defer func(p time.Duration) { domainPoll = p }(domainPoll)
	domainPoll = time.Millisecond
	f := newFake(t)
	env := map[string]string{"COMPUTE_API_KEY": goodKey, "COMPUTE_API_URL": f.URL}
	f.json("POST /domains", 201, testDomain("pending", nil))

	t.Run("prints the two records exactly as the API gives them", func(t *testing.T) {
		r := cli(t, env, "", "domains", "add", "App.Example.com", "--service", "web")
		if r.code != 0 || !strings.Contains(r.stdout, "acme.app.impulse.run") || !strings.Contains(r.stdout, "_impulse-challenge.app.example.com") ||
			!strings.Contains(r.stdout, "impulse-domain=abc123") || !strings.Contains(r.stdout, "domains get app.example.com") {
			t.Fatalf("%+v", r)
		}
		c := f.called("POST /domains")[0]
		var body map[string]any
		json.Unmarshal(c.body, &body)
		if body["hostname"] != "App.Example.com" || body["service"] != "web" || c.idem == "" {
			t.Fatalf("its request: %s (key %q)", c.body, c.idem)
		}
		cli(t, env, "", "domains", "add", "x.example.com")
		calls := f.called("POST /domains")
		if strings.Contains(string(calls[len(calls)-1].body), "service") {
			t.Fatalf("no service named, one sent: %s", calls[len(calls)-1].body)
		}
	})

	t.Run("--wait says what it waits for, once each, until it is active", func(t *testing.T) {
		states(f, "GET /domains/dom_1", testDomain("pending", txtMissing), testDomain("pending", txtMissing), testDomain("issuing", nil),
			testDomain("active", nil))
		r := cli(t, env, "", "domains", "add", "app.example.com", "--wait")
		if r.code != 0 || !strings.Contains(r.stdout, "app.example.com is active.") || strings.Count(r.stderr, "isn't seen yet") != 1 ||
			strings.Count(r.stderr, "Waiting: issuing: verified; its certificate is on its way") != 1 || strings.Count(r.stderr, "Waiting: pending\n") != 1 {
			t.Fatalf("%+v", r)
		}
	})

	t.Run("--wait ends when the domain fails, saying why", func(t *testing.T) {
		states(f, "GET /domains/dom_1", testDomain("failed", map[string]any{"code": "claimed_elsewhere",
			"message": "Another environment proved this name, and it moved there."}))
		r := cli(t, env, "", "domains", "add", "app.example.com", "--wait")
		if r.code != exitFailed || !strings.Contains(r.stderr, "moved there") || !strings.Contains(r.stderr, "domains check app.example.com --wait") {
			t.Fatalf("%+v", r)
		}
	})

	t.Run("--json --wait streams events", func(t *testing.T) {
		states(f, "GET /domains/dom_1", testDomain("pending", txtMissing), testDomain("active", nil))
		r := cli(t, env, "", "domains", "add", "app.example.com", "--wait", "--json")
		lines := strings.Split(strings.TrimSpace(r.stdout), "\n")
		var events []string
		for _, l := range lines {
			var e map[string]any
			if err := json.Unmarshal([]byte(l), &e); err != nil {
				t.Fatalf("not JSON Lines: %q", r.stdout)
			}
			events = append(events, e["event"].(string))
		}
		if r.code != 0 || strings.Join(events, " ") != "added waiting waiting done" {
			t.Fatalf("%d %v\n%s", r.code, events, r.stdout)
		}
	})

	// Last of the cases that read the domain: a wait that times out may
	// leave its last read on its way to the fake, to be answered by the
	// next case's states and take its first.
	t.Run("--wait times out, the checks going on", func(t *testing.T) {
		states(f, "GET /domains/dom_1", testDomain("pending", txtMissing))
		r := cli(t, env, "", "domains", "add", "app.example.com", "--wait", "--timeout", "30ms")
		if r.code != exitTimedOut || !strings.Contains(r.stderr, "domains get app.example.com") {
			t.Fatalf("%+v", r)
		}
	})

	t.Run("a name refused is a refusal", func(t *testing.T) {
		f.on("POST /domains", func(w http.ResponseWriter, _ *http.Request, _ []byte) { problem(w, 422, "invalid_params") })
		if r := cli(t, env, "", "domains", "add", "co.uk"); r.code != exitRefused {
			t.Fatalf("%+v", r)
		}
		if r := cli(t, env, "", "domains", "add"); r.code != exitUsage {
			t.Fatalf("no name: %+v", r)
		}
	})
}

func TestDomainsListMoveCheckRemove(t *testing.T) {
	f := newFake(t)
	env := map[string]string{"COMPUTE_API_KEY": goodKey, "COMPUTE_API_URL": f.URL}
	f.json("GET /domains", 200, map[string]any{"items": []any{testDomain("pending", txtMissing)}, "next_cursor": nil})
	r := cli(t, env, "", "domains", "list", "--service", "web")
	if r.code != 0 || !strings.Contains(r.stdout, "app.example.com") || !strings.Contains(r.stdout, "txt_missing") ||
		f.called("GET /domains")[0].query != "service=web" {
		t.Fatalf("list: %+v", r)
	}

	moved := testDomain("issuing", nil)
	moved["service"] = nil
	f.on("PATCH /domains/app.example.com", func(w http.ResponseWriter, r *http.Request, b []byte) { writeJSON(w, 200, moved) })
	if r := cli(t, env, "", "domains", "move", "app.example.com", "--none"); r.code != 0 || !strings.Contains(r.stdout, "serves no service") {
		t.Fatalf("to none: %+v", r)
	}
	if b := string(f.called("PATCH /domains/app.example.com")[0].body); strings.TrimSpace(b) != `{"service":null}` {
		t.Fatalf("to none sent %s", b)
	}
	moved["service"] = map[string]any{"id": "srv_2", "name": "api"}
	if r := cli(t, env, "", "domains", "move", "app.example.com", "--service", "api"); r.code != 0 || !strings.Contains(r.stdout, "serves api") {
		t.Fatalf("to api: %+v", r)
	}
	if b := string(f.called("PATCH /domains/app.example.com")[1].body); strings.TrimSpace(b) != `{"service":"api"}` {
		t.Fatalf("to api sent %s", b)
	}
	for _, args := range [][]string{{"app.example.com"}, {"app.example.com", "--none", "--service", "api"}, {"--none"}} {
		if r := cli(t, env, "", append([]string{"domains", "move"}, args...)...); r.code != exitUsage {
			t.Errorf("move %v: %+v", args, r)
		}
	}

	f.json("POST /domains/app.example.com/check", 200, testDomain("pending", txtMissing))
	r = cli(t, env, "", "domains", "check", "app.example.com")
	if r.code != 0 || !strings.Contains(r.stdout, "isn't seen yet") || !strings.Contains(r.stdout, "SEEN") ||
		f.called("POST /domains/app.example.com/check")[0].idem == "" {
		t.Fatalf("check: %+v", r)
	}
	r = cli(t, env, "", "domains", "check", "app.example.com", "--json")
	var d map[string]any
	if err := json.Unmarshal([]byte(r.stdout), &d); err != nil || d["state"] != "pending" {
		t.Fatalf("check --json: %+v", r)
	}

	f.on("DELETE /domains/app.example.com", func(w http.ResponseWriter, _ *http.Request, _ []byte) { w.WriteHeader(204) })
	if r := cli(t, env, "", "domains", "remove", "app.example.com"); r.code != 0 || !strings.Contains(r.stdout, "Removed app.example.com") {
		t.Fatalf("remove: %+v", r)
	}
	if r := cli(t, env, "", "domains", "remove", "gone.example.com"); r.code != exitNotFound {
		t.Fatalf("remove what isn't there: %+v", r)
	}
}
