package app

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func setupDeployFake(t *testing.T, existing map[string]bool) (*fakeAPI, *httptest.Server) {
	t.Helper()
	f := newFake(t)
	blobs := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body)
		w.WriteHeader(200)
	}))
	t.Cleanup(blobs.Close)

	f.json("POST /uploads", 201, map[string]any{
		"id":          "upl_1",
		"put_url":     blobs.URL + "/b/upl_1",
		"put_headers": map[string]string{},
		"expires_at":  "t",
	})
	f.on("POST /services", func(w http.ResponseWriter, _ *http.Request, body []byte) {
		var req map[string]any
		json.Unmarshal(body, &req)
		name, _ := req["name"].(string)
		kind, _ := req["kind"].(string)
		if kind == "" {
			kind = "http"
		}
		existing[name] = true
		writeJSON(w, 201, map[string]any{
			"id": "srv_1", "name": name, "kind": kind, "state": "active", "revision": "1", "created_at": "t",
		})
	})
	for _, svc := range []string{"web", "worker"} {
		svc := svc
		f.on("GET /services/"+svc, func(w http.ResponseWriter, _ *http.Request, _ []byte) {
			if !existing[svc] {
				problem(w, 404, "resource_not_found")
				return
			}
			writeJSON(w, 200, map[string]any{
				"id": "srv_1", "name": svc, "kind": "http", "state": "active", "revision": "1", "created_at": "t",
				"url": "https://" + svc + "--first.app.example",
			})
		})
		f.on("PATCH /services/"+svc, func(w http.ResponseWriter, _ *http.Request, _ []byte) {
			writeJSON(w, 200, map[string]any{
				"id": "op_upd", "kind": "service.update", "state": "succeeded", "terminal": true, "accepted_at": "t", "updated_at": "t",
			})
		})
		f.json("POST /services/"+svc+"/deployments", 202, map[string]any{
			"id": "op_1", "kind": "deployment.create", "state": "queued", "terminal": false,
			"resource_id": "dpl_1", "accepted_at": "t", "updated_at": "t",
		})
		f.json("GET /services/"+svc+"/deployments/dpl_1", 200, map[string]any{
			"id": "dpl_1", "service": svc, "state": "active", "created_at": "t",
		})
	}
	f.json("GET /operations/op_1", 200, map[string]any{
		"id": "op_1", "kind": "deployment.create", "state": "succeeded", "terminal": true,
		"resource_id": "dpl_1", "accepted_at": "t", "updated_at": "t",
	})
	f.on("PUT /env/NODE_ENV", func(w http.ResponseWriter, r *http.Request, _ []byte) {
		writeJSON(w, 200, map[string]any{"name": "NODE_ENV", "scope": r.URL.Query().Get("scope"), "secret": false, "value": "production"})
	})
	f.on("PUT /env/LOG_LEVEL", func(w http.ResponseWriter, r *http.Request, _ []byte) {
		writeJSON(w, 200, map[string]any{"name": "LOG_LEVEL", "scope": r.URL.Query().Get("scope"), "secret": false, "value": "info"})
	})
	return f, blobs
}

func TestDeployManifestCreateAndOverrides(t *testing.T) {
	existing := map[string]bool{}
	f, _ := setupDeployFake(t, existing)

	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "server.js"), []byte("console.log(1)\n"), 0o644)
	manifestYAML := `
version: 1
project: demo
services:
  web:
    kind: web
    root: apps/web
    builder: node
    dockerfile: Dockerfile.web
    port: 3000
    command: "node server.js"
    healthcheck:
      path: /health
      interval_seconds: 10
      timeout_seconds: 5
    scaling:
      min: 0
      max: 3
    firewall_policy: allowlist
    bindings:
      - db
      - binding: media
        access: read_write
        prefix: uploads/
        previews: true
    env:
      NODE_ENV: production
      LOG_LEVEL: info
`
	os.WriteFile(filepath.Join(dir, "impulse.yaml"), []byte(manifestYAML), 0o644)

	env := map[string]string{"COMPUTE_API_KEY": goodKey, "COMPUTE_API_URL": f.URL, "HOME": t.TempDir()}

	// Auto-discovers single service without --service, creates with full ServiceCreate, applies env, CLI --builder overrides manifest.
	r := cli(t, env, "", "deploy", dir, "--create", "--builder", "dockerfile")
	if r.code != 0 || r.stdout != "https://web--first.app.example\n" {
		t.Fatalf("deploy create: %+v", r)
	}

	creates := f.called("POST /services")
	if len(creates) != 1 {
		t.Fatalf("expected 1 POST /services, got %d", len(creates))
	}
	var sc map[string]any
	if err := json.Unmarshal(creates[0].body, &sc); err != nil {
		t.Fatal(err)
	}
	if sc["name"] != "web" || sc["kind"] != "http" || sc["firewall_policy"] != "allowlist" {
		t.Fatalf("unexpected ServiceCreate: %v", sc)
	}
	hc, _ := sc["health_check"].(map[string]any)
	if hc["path"] != "/health" || hc["timeout_seconds"] != float64(5) {
		t.Fatalf("unexpected health_check: %v", hc)
	}
	scaling, _ := sc["scaling"].(map[string]any)
	if scaling["min_instances"] != float64(0) || scaling["max_instances"] != float64(3) {
		t.Fatalf("unexpected scaling: %v", scaling)
	}
	rt, _ := sc["runtime"].(map[string]any)
	if rt["port"] != float64(3000) {
		t.Fatalf("unexpected runtime: %v", rt)
	}
	bindings, _ := sc["bindings"].([]any)
	if len(bindings) != 2 {
		t.Fatalf("expected 2 bindings, got %v", bindings)
	}
	b1, _ := bindings[1].(map[string]any)
	if b1["binding"] != "media" || b1["prefix"] != "uploads/" || b1["previews"] != true {
		t.Fatalf("unexpected second binding: %v", b1)
	}

	// Verify env vars were applied to service scope.
	if len(f.called("PUT /env/NODE_ENV")) != 1 || f.called("PUT /env/NODE_ENV")[0].query != "scope=web" {
		t.Fatalf("expected NODE_ENV set for web: %+v", f.called("PUT /env/NODE_ENV"))
	}
	if len(f.called("PUT /env/LOG_LEVEL")) != 1 || f.called("PUT /env/LOG_LEVEL")[0].query != "scope=web" {
		t.Fatalf("expected LOG_LEVEL set for web: %+v", f.called("PUT /env/LOG_LEVEL"))
	}

	// Verify CLI --builder overrode manifest builder while root & dockerfile came from manifest.
	var dep map[string]any
	json.Unmarshal(f.called("POST /services/web/deployments")[0].body, &dep)
	src, _ := dep["source"].(map[string]any)
	if src["builder"] != "dockerfile" || src["dockerfile_path"] != "Dockerfile.web" || src["root"] != "apps/web" {
		t.Fatalf("unexpected source: %v", src)
	}
}

func TestDeployManifestReconcileExistingAndMultiService(t *testing.T) {
	existing := map[string]bool{"web": true, "worker": true}
	f, _ := setupDeployFake(t, existing)

	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "server.js"), []byte("console.log(1)\n"), 0o644)
	manifestPath := filepath.Join(dir, "custom-impulse.yaml")
	os.WriteFile(manifestPath, []byte(`
version: 1
services:
  web:
    firewall_policy: allowlist
    scaling:
      min: 1
      max: 4
    healthcheck:
      path: /ready
      timeout_seconds: 3
    bindings:
      - db
    env:
      NODE_ENV: production
  worker:
    kind: worker
    bindings:
      - db
`), 0o644)

	env := map[string]string{"COMPUTE_API_KEY": goodKey, "COMPUTE_API_URL": f.URL, "HOME": t.TempDir()}

	// Multi-service manifest without --service fails cleanly listing available services.
	r := cli(t, env, "", "deploy", dir, "-f", manifestPath)
	if r.code != exitUsage || !strings.Contains(r.stderr, "web") || !strings.Contains(r.stderr, "worker") {
		t.Fatalf("expected multi-service error listing web and worker, got: %+v", r)
	}

	// Selecting --service web reconciles via PATCH /services/web before deploying.
	r = cli(t, env, "", "deploy", dir, "--file", manifestPath, "--service", "web")
	if r.code != 0 {
		t.Fatalf("deploy reconcile failed: %+v", r)
	}
	patches := f.called("PATCH /services/web")
	if len(patches) != 1 {
		t.Fatalf("expected 1 PATCH /services/web, got %d", len(patches))
	}
	var upd map[string]any
	json.Unmarshal(patches[0].body, &upd)
	if upd["firewall_policy"] != "allowlist" {
		t.Fatalf("expected firewall_policy allowlist in PATCH: %v", upd)
	}
	bindings, _ := upd["bindings"].([]any)
	if len(bindings) != 1 {
		t.Fatalf("expected 1 binding in PATCH: %v", upd)
	}

	// --no-manifest ignores auto-discovered impulse.yaml.
	os.WriteFile(filepath.Join(dir, "impulse.yaml"), []byte("version: 1\nservices:\n  web:\n    firewall_policy: allowlist\n"), 0o644)
	beforePatches := len(f.called("PATCH /services/web"))
	r = cli(t, env, "", "deploy", dir, "--no-manifest", "--service", "web")
	if r.code != 0 || len(f.called("PATCH /services/web")) != beforePatches {
		t.Fatalf("--no-manifest should skip reconciliation: %+v", r)
	}
}

func TestBindingsListAndServicesGetBindings(t *testing.T) {
	f := newFake(t)
	f.json("GET /bindings", 200, map[string]any{
		"items": []map[string]any{
			{
				"name":            "db",
				"service_type":    "postgres",
				"credential_mode": "proxied",
				"env_names":       []string{"DATABASE_URL", "PGHOST"},
				"plain_names":     []string{"PGHOST"},
				"generation":      "gen_2",
				"updated_at":      "2026-12-01T00:00:00Z",
			},
			{
				"name":            "storage",
				"service_type":    "s3",
				"credential_mode": "per_workload",
				"env_names":       []string{"AWS_ENDPOINT_URL_S3", "S3_BUCKET"},
				"plain_names":     []string{"AWS_ENDPOINT_URL_S3", "S3_BUCKET"},
				"generation":      "gen_1",
				"updated_at":      "2026-12-01T00:00:00Z",
			},
		},
	})
	f.json("GET /services/web", 200, map[string]any{
		"id":                 "srv_1",
		"name":               "web",
		"kind":               "http",
		"state":              "active",
		"current_deployment": "dpl_1",
		"url":                "https://web--first.app.example",
		"revision":           "1",
		"created_at":         "2026-12-01T00:00:00Z",
		"bindings": []map[string]any{
			{
				"binding":    "db",
				"access":     "read_write",
				"generation": "gen_2",
				"previews":   true,
				"stale":      false,
				"shadowed":   []string{},
			},
			{
				"binding":    "storage",
				"access":     "read_write",
				"prefix":     "uploads/",
				"generation": "gen_1",
				"previews":   false,
				"stale":      true,
				"shadowed":   []string{},
			},
		},
	})

	env := map[string]string{"COMPUTE_API_KEY": goodKey, "COMPUTE_API_URL": f.URL}

	// Tabular bindings list.
	r := cli(t, env, "", "bindings", "list")
	if r.code != 0 {
		t.Fatalf("bindings list: %+v", r)
	}
	for _, want := range []string{"NAME", "TYPE", "MODE", "ENV VARS", "GENERATION", "db", "postgres", "proxied", "DATABASE_URL, PGHOST", "gen_2", "storage", "per_workload"} {
		if !strings.Contains(r.stdout, want) {
			t.Errorf("bindings list stdout missing %q:\n%s", want, r.stdout)
		}
	}

	// JSON bindings list.
	rj := cli(t, env, "", "bindings", "list", "--json")
	if rj.code != 0 {
		t.Fatalf("bindings list --json: %+v", rj)
	}
	var parsed map[string]any
	if err := json.Unmarshal([]byte(rj.stdout), &parsed); err != nil {
		t.Fatalf("invalid json: %v\n%s", err, rj.stdout)
	}
	items, _ := parsed["items"].([]any)
	if len(items) != 2 {
		t.Fatalf("expected 2 items in JSON, got %v", items)
	}

	// services get displays attached bindings.
	rs := cli(t, env, "", "services", "get", "web")
	if rs.code != 0 {
		t.Fatalf("services get: %+v", rs)
	}
	for _, want := range []string{"bindings:", "- db (", "access=read_write", "previews=on", "gen=gen_2", "- storage (", "prefix=uploads/", "previews=off", "stale"} {
		if !strings.Contains(rs.stdout, want) {
			t.Errorf("services get stdout missing %q:\n%s", want, rs.stdout)
		}
	}
}

func TestRunAndDevZeroDotEnvInMemoryInjection(t *testing.T) {
	f := newFake(t)
	f.on("GET /env", func(w http.ResponseWriter, r *http.Request, _ []byte) {
		scope := r.URL.Query().Get("scope")
		if scope == "web" {
			writeJSON(w, 200, map[string]any{
				"items": []map[string]any{
					{"name": "APP_ENV", "scope": "web", "secret": false, "value": "staging-web"},
					{"name": "SERVICE_ONLY", "scope": "web", "secret": false, "value": "svc-val"},
					{"name": "API_SECRET", "scope": "web", "secret": true, "value": nil},
				},
			})
			return
		}
		writeJSON(w, 200, map[string]any{
			"items": []map[string]any{
				{"name": "APP_ENV", "scope": "environment", "secret": false, "value": "base-env"},
				{"name": "SHARED_FLAG", "scope": "environment", "secret": false, "value": "enabled"},
			},
		})
	})
	f.json("GET /bindings", 200, map[string]any{
		"items": []map[string]any{
			{
				"name":            "db",
				"service_type":    "postgres",
				"credential_mode": "proxied",
				"env_names":       []string{"DATABASE_URL"},
				"plain_names":     []string{},
				"generation":      "gen_1",
				"updated_at":      "2026-12-01T00:00:00Z",
			},
		},
	})

	dir := t.TempDir()
	manifestPath := filepath.Join(dir, "impulse.yaml")
	os.WriteFile(manifestPath, []byte(`
version: 1
services:
  web:
    command: "printf '%s|%s|%s' \"$SHARED_FLAG\" \"$SERVICE_ONLY\" \"$FROM_MANIFEST\""
    bindings:
      - db
    env:
      FROM_MANIFEST: yaml-value
`), 0o644)

	// Run inside temp dir to assert zero .env file is ever written to disk.
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(wd) })

	env := map[string]string{"COMPUTE_API_KEY": goodKey, "COMPUTE_API_URL": f.URL}

	// 1. run -- <cmd> injects in memory, warns on proxied binding, forwards stdout, writes zero .env.
	r := cli(t, env, "", "run", "--service", "web", "--print-keys", "--", "sh", "-c", `printf "%s|%s|%s|%s" "$APP_ENV" "$SHARED_FLAG" "$SERVICE_ONLY" "$FROM_MANIFEST"`)
	if r.code != 0 {
		t.Fatalf("run failed: %+v", r)
	}
	if r.stdout != "staging-web|enabled|svc-val|yaml-value" {
		t.Fatalf("run stdout = %q, want %q", r.stdout, "staging-web|enabled|svc-val|yaml-value")
	}
	if !strings.Contains(r.stderr, "proxied") || !strings.Contains(r.stderr, "DATABASE_URL") {
		t.Errorf("expected proxied binding warning in stderr, got:\n%s", r.stderr)
	}
	if !strings.Contains(r.stderr, "Injected env keys: APP_ENV, FROM_MANIFEST, SERVICE_ONLY, SHARED_FLAG") {
		t.Errorf("expected sorted keys in stderr, got:\n%s", r.stderr)
	}
	// Ensure --print-keys never prints values.
	if strings.Contains(r.stderr, "staging-web") || strings.Contains(r.stderr, "yaml-value") || strings.Contains(r.stderr, "svc-val") {
		t.Errorf("--print-keys leaked env values into stderr:\n%s", r.stderr)
	}
	if _, err := os.Stat(filepath.Join(dir, ".env")); !os.IsNotExist(err) {
		t.Fatalf(".env file must NEVER be created on disk (err=%v)", err)
	}

	// 2. dev without -- <cmd> runs manifest command via sh -c.
	rd := cli(t, env, "", "dev")
	if rd.code != 0 || rd.stdout != "enabled|svc-val|yaml-value" {
		t.Fatalf("dev manifest command: %+v", rd)
	}
	if _, err := os.Stat(filepath.Join(dir, ".env")); !os.IsNotExist(err) {
		t.Fatalf(".env file must NEVER be created by dev (err=%v)", err)
	}

	// 3. Forward non-zero child exit code cleanly.
	rx := cli(t, env, "", "run", "--", "sh", "-c", "exit 7")
	if rx.code != 7 {
		t.Fatalf("expected exit 7, got %+v", rx)
	}

	// 4. --dry-run prints only variable names (never values) and does not execute command.
	sentinel := filepath.Join(dir, "ran.marker")
	rdry := cli(t, env, "", "run", "--dry-run", "--", "sh", "-c", "touch "+sentinel)
	if rdry.code != 0 {
		t.Fatalf("dry-run failed: %+v", rdry)
	}
	if _, err := os.Stat(sentinel); !os.IsNotExist(err) {
		t.Fatalf("dry-run executed child command (sentinel exists: %v)", err)
	}
	for _, k := range []string{"APP_ENV", "FROM_MANIFEST", "SERVICE_ONLY", "SHARED_FLAG"} {
		if !strings.Contains(rdry.stdout, k) {
			t.Errorf("dry-run stdout missing key %q:\n%s", k, rdry.stdout)
		}
	}
	for _, val := range []string{"staging-web", "enabled", "svc-val", "yaml-value"} {
		if strings.Contains(rdry.stdout+rdry.stderr, val) {
			t.Errorf("dry-run leaked value %q:\nstdout=%s\nstderr=%s", val, rdry.stdout, rdry.stderr)
		}
	}

	// 5. Flags after -- are passed verbatim to child command (never interpreted by CLI).
	rverb := cli(t, env, "", "run", "--", "printf", "%s:%s", "--api", "child-flag")
	if rverb.code != 0 || rverb.stdout != "--api:child-flag" {
		t.Fatalf("verbatim flags after -- failed: %+v", rverb)
	}

	// 6. --dry-run --json returns structured keys without values.
	rdryJSON := cli(t, env, "", "run", "--dry-run", "--json")
	if rdryJSON.code != 0 {
		t.Fatalf("dry-run --json failed: %+v", rdryJSON)
	}
	if strings.Contains(rdryJSON.stdout, "staging-web") || strings.Contains(rdryJSON.stdout, "yaml-value") {
		t.Fatalf("dry-run --json leaked values:\n%s", rdryJSON.stdout)
	}
	var dryOut map[string]any
	if err := json.Unmarshal([]byte(rdryJSON.stdout), &dryOut); err != nil {
		t.Fatalf("dry-run --json invalid: %v\n%s", err, rdryJSON.stdout)
	}
	if dryOut["service"] != "web" {
		t.Fatalf("expected service web in dry-run JSON: %v", dryOut)
	}

	// 7. dev without manifest command and without -- <cmd> returns usage error.
	rdevErr := cli(t, env, "", "dev", "--no-manifest")
	if rdevErr.code != exitUsage {
		t.Fatalf("expected exitUsage for dev without command: %+v", rdevErr)
	}

	// 8. Verify no .env* file exists anywhere in dir.
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".env") {
			t.Fatalf("unexpected %s created on disk", e.Name())
		}
	}
}
