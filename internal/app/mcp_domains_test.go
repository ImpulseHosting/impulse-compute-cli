package app

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

// The domain tools: an add answers the two records to make as the API
// gives them, a check what the domain waits for, a list each domain; an
// API refusal comes back with its code.
func TestMCPDomains(t *testing.T) {
	f := newFake(t)
	f.json("POST /domains", 201, testDomain("pending", nil))
	f.json("POST /domains/app.example.com/check", 200, testDomain("pending", txtMissing))
	f.json("GET /domains", 200, map[string]any{"items": []any{testDomain("issuing", nil)}, "next_cursor": nil})
	cs := mcpSession(t, f, session{})

	out, errText := callTool(t, cs, "domain_add", map[string]any{"hostname": "app.example.com", "service": "web"})
	recs, _ := out["records"].([]any)
	if errText != "" || out["state"] != "pending" || out["service"] != "web" || len(recs) != 2 ||
		recs[1].(map[string]any)["value"] != "impulse-domain=abc123" || recs[1].(map[string]any)["name"] != "_impulse-challenge.app.example.com" {
		t.Fatalf("add: %v %q", out, errText)
	}
	var body map[string]any
	json.Unmarshal(f.called("POST /domains")[0].body, &body)
	if body["hostname"] != "app.example.com" || body["service"] != "web" {
		t.Fatalf("add sent %v", body)
	}
	out, errText = callTool(t, cs, "domain_check", map[string]any{"domain": "app.example.com"})
	if errText != "" || out["reason"] != "txt_missing" || !strings.Contains(out["reason_message"].(string), "isn't seen yet") {
		t.Fatalf("check: %v %q", out, errText)
	}
	out, errText = callTool(t, cs, "domain_list", map[string]any{"service": "web"})
	if ds, _ := out["domains"].([]any); errText != "" || len(ds) != 1 || f.called("GET /domains")[0].query != "service=web" {
		t.Fatalf("list: %v %q", out, errText)
	}
	f.on("POST /domains", func(w http.ResponseWriter, _ *http.Request, _ []byte) { problem(w, 409, "name_conflict") })
	if _, errText := callTool(t, cs, "domain_add", map[string]any{"hostname": "app.example.com"}); !strings.Contains(errText, "name_conflict (409)") {
		t.Fatalf("a conflict: %q", errText)
	}
}
