package app

import (
	"net/http"
	"strings"
	"testing"
)

// preview_list answers each pull request's preview: its URL once active,
// why it has none otherwise; an API refusal comes back with its code.
func TestMCPPreviews(t *testing.T) {
	f := newFake(t)
	f.json("GET /services/web/previews", 200, map[string]any{"items": []any{
		testPreview(12, "active", "https://web-pr-12-k3v9q2xa--acme.app.test", nil),
		testPreview(13, "waiting", nil, "waiting for one of the plan's 2 previews")}, "next_cursor": nil})
	cs := mcpSession(t, f, session{})
	out, errText := callTool(t, cs, "preview_list", map[string]any{"service": "web"})
	ps, _ := out["previews"].([]any)
	if errText != "" || len(ps) != 2 || ps[0].(map[string]any)["url"] != "https://web-pr-12-k3v9q2xa--acme.app.test" ||
		ps[1].(map[string]any)["reason"] != "waiting for one of the plan's 2 previews" || ps[1].(map[string]any)["url"] != nil {
		t.Fatalf("list: %v %q", out, errText)
	}
	if _, errText := callTool(t, cs, "preview_list", map[string]any{"service": "nope"}); !strings.Contains(errText, "(404)") {
		t.Fatalf("an unknown service: %q", errText)
	}
}

// alert_list answers the environment's open alerts (resolved too when
// asked), page by page.
func TestMCPAlerts(t *testing.T) {
	f := newFake(t)
	var states []string
	f.on("GET /alerts", func(w http.ResponseWriter, r *http.Request, _ []byte) {
		states = append(states, r.URL.Query().Get("state"))
		writeJSON(w, 200, map[string]any{"items": []any{testAlert("alr_1", "held", "srv_1", "warning", "held", "open")}, "next_cursor": nil,
			"feed_cursor": "head"})
	})
	cs := mcpSession(t, f, session{})
	out, errText := callTool(t, cs, "alert_list", map[string]any{})
	as, _ := out["alerts"].([]any)
	if errText != "" || len(as) != 1 || as[0].(map[string]any)["kind"] != "held" || states[0] != "open" {
		t.Fatalf("open: %v %q %v", out, errText, states)
	}
	if _, errText := callTool(t, cs, "alert_list", map[string]any{"resolved": true}); errText != "" || states[1] != "" {
		t.Fatalf("with resolved: %q %v", errText, states)
	}
}
