package app

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

// testVulnerability is a finding as the API answers it.
func testVulnerability(id, advisory, severity, pkg, version string, fixed any, alerts, malicious bool) map[string]any {
	return map[string]any{"id": id, "advisory": map[string]any{"id": advisory, "aliases": []string{}, "summary": "a flaw in " + pkg,
		"severity": severity, "score": nil, "malicious": malicious, "published_at": nil, "modified_at": "2026-11-18T10:00:00Z",
		"url": "https://osv.dev/vulnerability/" + advisory},
		"package":  map[string]any{"ecosystem": "npm", "name": pkg, "version": version, "paths": []string{"/app/node_modules/" + pkg + "/package.json"}},
		"fixed_in": fixed, "platform_managed": false, "alerts": alerts, "found_at": "2026-11-18T10:00:00Z"}
}

// vulnerabilitiesFake answers a service's findings in two pages, the second
// read only within the deployment the first named.
func vulnerabilitiesFake(t *testing.T) (*fakeAPI, map[string]string, *[]string) {
	f := newFake(t)
	env := map[string]string{"COMPUTE_API_KEY": goodKey, "COMPUTE_API_URL": f.URL}
	var queries []string
	sbom := map[string]any{"state": "complete", "reason": nil, "packages": 12, "os": "Debian GNU/Linux 13 (trixie)", "notes": []string{},
		"scanned_at": "2026-11-18T09:00:00Z"}
	f.on("GET /services/web/vulnerabilities", func(w http.ResponseWriter, r *http.Request, _ []byte) {
		queries = append(queries, r.URL.RawQuery)
		page := map[string]any{"service": "srv_1", "deployment": "dpl_1", "sbom": sbom, "advisories_updated_at": "2026-11-18T09:30:00Z"}
		if r.URL.Query().Get("cursor") == "" {
			page["items"] = []any{testVulnerability("vul_3", "GHSA-aaaa-bbbb-cccc", "high", "lodash", "4.17.20", "4.17.21", true, false),
				testVulnerability("vul_2", "GHSA-dddd-eeee-ffff", "low", "minimist", "1.2.5", nil, false, false)}
			page["next_cursor"] = "page-2"
		} else {
			page["items"] = []any{testVulnerability("vul_1", "MAL-2026-1", "critical", "evil-pkg", "1.0.0", nil, true, true)}
			page["next_cursor"] = nil
		}
		writeJSON(w, 200, page)
	})
	return f, env, &queries
}

// services vulnerabilities reads every page within the first page's
// deployment, shows the ones that alert (a malicious package first) and
// counts the rest; --all shows them; --json answers the whole list.
func TestServiceVulnerabilities(t *testing.T) {
	_, env, queries := vulnerabilitiesFake(t)
	r := cli(t, env, "", "services", "vulnerabilities", "web")
	if r.code != 0 || !strings.Contains(r.stdout, "Deployment dpl_1: 12 packages (complete), advisories as of 2026-11-18T09:30:00Z.") {
		t.Fatalf("list: %+v", r)
	}
	mal, high := strings.Index(r.stdout, "MAL-2026-1"), strings.Index(r.stdout, "GHSA-aaaa-bbbb-cccc")
	if mal < 0 || high < 0 || mal > high || !strings.Contains(r.stdout, "malicious") || strings.Contains(r.stdout, "GHSA-dddd-eeee-ffff") ||
		!strings.Contains(r.stdout, "1 more raise no alert") || !strings.Contains(r.stdout, "4.17.21") {
		t.Fatalf("list: %s", r.stdout)
	}
	if q := *queries; len(q) != 2 || q[0] != "" || !strings.Contains(q[1], "deployment=dpl_1") || !strings.Contains(q[1], "cursor=page-2") {
		t.Fatalf("its requests: %q", q)
	}
	if r := cli(t, env, "", "services", "vulnerabilities", "web", "--all"); r.code != 0 || !strings.Contains(r.stdout, "GHSA-dddd-eeee-ffff") ||
		strings.Contains(r.stdout, "raise no alert") {
		t.Fatalf("--all: %+v", r)
	}
	r = cli(t, env, "", "services", "vulnerabilities", "web", "--json")
	var page map[string]any
	if r.code != 0 || json.Unmarshal([]byte(r.stdout), &page) != nil || len(page["items"].([]any)) != 3 || page["next_cursor"] != nil {
		t.Fatalf("--json: %+v", r)
	}
	if r := cli(t, env, "", "services", "vulnerabilities"); r.code != 2 {
		t.Fatalf("no service: %+v", r)
	}
}

// A deployment with no list of its packages says why, and how to make one;
// one with none affected says so.
func TestServiceVulnerabilitiesWithoutFindings(t *testing.T) {
	f := newFake(t)
	env := map[string]string{"COMPUTE_API_KEY": goodKey, "COMPUTE_API_URL": f.URL}
	f.json("GET /services/old/vulnerabilities", 200, map[string]any{"service": "srv_2", "deployment": "dpl_9", "advisories_updated_at": nil,
		"sbom":  map[string]any{"state": "unavailable", "reason": "not_scanned", "packages": 0, "os": nil, "notes": []string{}, "scanned_at": nil},
		"items": []any{}, "next_cursor": nil})
	if r := cli(t, env, "", "services", "vulnerabilities", "old"); r.code != 0 ||
		!strings.Contains(r.stdout, "it was built before packages were listed. Deploying it again makes one.") {
		t.Fatalf("not scanned: %+v", r)
	}
	f.json("GET /services/new/vulnerabilities", 200, map[string]any{"service": "srv_3", "deployment": "dpl_8", "advisories_updated_at": nil,
		"sbom": map[string]any{"state": "partial", "reason": nil, "packages": 3, "os": nil, "notes": []string{"a bound was reached"},
			"scanned_at": "2026-11-18T09:00:00Z"}, "items": []any{}, "next_cursor": nil})
	if r := cli(t, env, "", "services", "vulnerabilities", "new"); r.code != 0 || !strings.Contains(r.stdout, "advisories not read yet") ||
		!strings.Contains(r.stdout, "note: a bound was reached") || !strings.Contains(r.stdout, "No known vulnerabilities.") {
		t.Fatalf("none found: %+v", r)
	}
}

// MCP's vulnerability_list reads every page and says how complete the list
// is.
func TestMCPVulnerabilityList(t *testing.T) {
	f, _, queries := vulnerabilitiesFake(t)
	out, msg := callTool(t, mcpSession(t, f, session{}), "vulnerability_list", map[string]any{"service": "web"})
	if msg != "" || out["sbom"] != "complete" || out["deployment"] != "dpl_1" || len(out["vulnerabilities"].([]any)) != 3 {
		t.Fatalf("vulnerability_list: %v %s", out, msg)
	}
	if q := *queries; len(q) != 2 || !strings.Contains(q[1], "deployment=dpl_1") {
		t.Fatalf("its requests: %q", q)
	}
	first := out["vulnerabilities"].([]any)[0].(map[string]any)
	if first["advisory"] != "GHSA-aaaa-bbbb-cccc" || first["fixed_in"] != "4.17.21" || first["alerts"] != true {
		t.Fatalf("a vulnerability: %v", first)
	}
}
