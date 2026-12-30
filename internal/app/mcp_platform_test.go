package app

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ImpulseHosting/impulse-compute-cli/internal/compute"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type unifiedMCPOpts struct {
	computeFake  *fakeAPI
	platformFake *fakeAPI
	readOnly     bool
	tools        string
	pinnedEnv    string
	projectID    string
	cwd          string
}

func unifiedMCPSession(t *testing.T, o unifiedMCPOpts) *mcp.ClientSession {
	t.Helper()
	a := &app{
		env:   Env{Getenv: func(string) string { return "" }, Version: "9.9.9"},
		ctx:   context.Background(),
		agent: "impulse-mcp",
	}
	var c *compute.Client
	var env *compute.Environment
	if o.computeFake != nil {
		o.computeFake.json("GET /environment", 200, map[string]any{
			"id": "env_1", "name": "first", "region": "dfw", "state": "active", "plan": "compute-pro", "limits": map[string]any{},
			"key": map[string]any{"id": "key_1", "name": "agent", "permissions": allPerms, "expires_at": nil},
		})
		var err error
		c, err = a.clientFor(o.computeFake.URL, goodKey)
		if err != nil {
			t.Fatal(err)
		}
		env, err = c.GetEnvironment(context.Background())
		if err != nil {
			t.Fatal(err)
		}
	}
	pc, err := a.platformClientFor(o.platformFake.URL, testPlatformKey)
	if err != nil {
		t.Fatal(err)
	}
	pt := &platformTarget{
		apiURL:    o.platformFake.URL,
		key:       testPlatformKey,
		projectID: or(o.projectID, "proj_1"),
		orgID:     "org_1",
		envSlot:   o.pinnedEnv,
	}
	s := a.newUnifiedMCPServer(c, env, pc, pt, o.readOnly, o.tools, o.pinnedEnv, o.cwd, t.TempDir())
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

var expectedAllPlatformMCPTools = []string{
	"platform_auth_users",
	"platform_cache_metrics",
	"platform_cdc_streams",
	"platform_dns_records",
	"platform_dns_zones",
	"platform_environment_create",
	"platform_environment_list",
	"platform_environment_promote",
	"platform_manifest_validate",
	"platform_messaging_dead_letters",
	"platform_messaging_subscriptions",
	"platform_messaging_topics",
	"platform_objects_buckets",
	"platform_objects_sts_rules",
	"platform_postgres_branch_create",
	"platform_postgres_branch_delete",
	"platform_postgres_branches",
	"platform_project_get",
	"platform_project_list",
	"platform_realtime_namespaces",
	"platform_search_indexes",
	"platform_secrets_list_names",
	"platform_service_get",
	"platform_service_list",
}

func TestPlatformMCPToolRegistrationAndFiltering(t *testing.T) {
	pf := newFakePlatform(t)
	cf := newFake(t)

	// 1. Platform-only MCP server registers all 19 Platform tools, never any reveal tool.
	cs := unifiedMCPSession(t, unifiedMCPOpts{platformFake: pf})
	got := toolNames(t, cs)
	if !slices.Equal(got, expectedAllPlatformMCPTools) {
		t.Fatalf("platform-only tools:\ngot:  %v\nwant: %v", got, expectedAllPlatformMCPTools)
	}
	for _, name := range got {
		if strings.Contains(name, "reveal") || strings.Contains(name, "key_create") || strings.Contains(name, "https_key") || strings.Contains(name, "credential") {
			t.Fatalf("MCP tool %q must never expose reveal or credential/key creation capabilities", name)
		}
	}

	// 2. Unified Compute + Platform server offers both sets together.
	both := toolNames(t, unifiedMCPSession(t, unifiedMCPOpts{computeFake: cf, platformFake: pf}))
	if !slices.Contains(both, "sandbox_create") || !slices.Contains(both, "platform_project_list") {
		t.Fatalf("unified MCP missing Compute or Platform tools: %v", both)
	}

	// 3. --read-only drops all mutating Platform tools (create/promote/branch_create/branch_delete).
	ro := toolNames(t, unifiedMCPSession(t, unifiedMCPOpts{platformFake: pf, readOnly: true}))
	for _, blocked := range []string{"platform_environment_create", "platform_environment_promote", "platform_postgres_branch_create", "platform_postgres_branch_delete"} {
		if slices.Contains(ro, blocked) {
			t.Fatalf("--read-only must not offer %q; got %v", blocked, ro)
		}
	}
	if len(ro) != len(expectedAllPlatformMCPTools)-4 {
		t.Fatalf("--read-only count = %d, want %d (%v)", len(ro), len(expectedAllPlatformMCPTools)-4, ro)
	}
	for _, wantRO := range []string{"platform_messaging_topics", "platform_messaging_subscriptions", "platform_messaging_dead_letters", "platform_cdc_streams"} {
		if !slices.Contains(ro, wantRO) {
			t.Fatalf("--read-only must still offer read-only tool %q; got %v", wantRO, ro)
		}
	}

	// 4. --tools filters across Compute and Platform tools cleanly.
	filtered := toolNames(t, unifiedMCPSession(t, unifiedMCPOpts{
		computeFake:  cf,
		platformFake: pf,
		tools:        "compute_services, platform_project_list, platform_secrets_list_names, unknown_tool",
	}))
	wantFiltered := []string{"compute_services", "platform_project_list", "platform_secrets_list_names"}
	if !slices.Equal(filtered, wantFiltered) {
		t.Fatalf("--tools filtered = %v, want %v", filtered, wantFiltered)
	}
}

func TestPlatformMCPEnvironmentPinningAndGuards(t *testing.T) {
	pf := newFakePlatform(t)

	// Pinned to "dev":
	devCS := unifiedMCPSession(t, unifiedMCPOpts{platformFake: pf, pinnedEnv: "dev"})

	// Promoting dev -> production or dev -> staging MUST be blocked when pinned to dev!
	if _, errMsg := callTool(t, devCS, "platform_environment_promote", map[string]any{"from": "dev", "to": "production"}); !strings.Contains(errMsg, `pinned to "dev"`) {
		t.Fatalf("expected pin block for promote to production, got err=%q", errMsg)
	}
	if _, errMsg := callTool(t, devCS, "platform_environment_promote", map[string]any{"from": "dev", "to": "staging"}); !strings.Contains(errMsg, `pinned to "dev"`) {
		t.Fatalf("expected pin block for promote to staging, got err=%q", errMsg)
	}
	if len(pf.called("POST /v1/projects/proj_1/environments/production/promote")) != 0 ||
		len(pf.called("POST /v1/projects/proj_1/environments/staging/promote")) != 0 {
		t.Fatalf("blocked promotions must not reach Platform API")
	}

	// Creating "production" or "staging" via MCP is ALWAYS blocked; creating "pr-99" blocked when pinned to "dev"; creating "dev" allowed.
	if _, errMsg := callTool(t, devCS, "platform_environment_create", map[string]any{"slug": "production"}); !strings.Contains(errMsg, "only allows dev or preview") {
		t.Fatalf("expected refusal creating production, got %q", errMsg)
	}
	if _, errMsg := callTool(t, devCS, "platform_environment_create", map[string]any{"slug": "pr-99"}); !strings.Contains(errMsg, `pinned to "dev"`) {
		t.Fatalf("expected pin refusal creating pr-99 while pinned to dev, got %q", errMsg)
	}
	if out, errMsg := callTool(t, devCS, "platform_environment_create", map[string]any{"slug": "dev", "git_branch": "dev"}); errMsg != "" || out["slug"] != "dev" {
		t.Fatalf("expected dev creation under dev pin to succeed: out=%v err=%q", out, errMsg)
	}

	// Branch creation & deletion under dev pin: allows dev and dev-feat, refuses staging & production.
	if _, errMsg := callTool(t, devCS, "platform_postgres_branch_create", map[string]any{"name": "staging"}); !strings.Contains(errMsg, `pinned to "dev"`) {
		t.Fatalf("expected branch pin block for staging, got %q", errMsg)
	}
	if _, errMsg := callTool(t, devCS, "platform_postgres_branch_create", map[string]any{"name": "production"}); !strings.Contains(errMsg, "production") {
		t.Fatalf("expected production branch refusal, got %q", errMsg)
	}
	if out, errMsg := callTool(t, devCS, "platform_postgres_branch_create", map[string]any{"name": "dev-mig", "from": "production", "ttl_hours": 24}); errMsg != "" || out["status"] != "ok" {
		t.Fatalf("expected dev-mig branch under dev pin: out=%v err=%q", out, errMsg)
	}
	if _, errMsg := callTool(t, devCS, "platform_postgres_branch_delete", map[string]any{"name": "staging"}); !strings.Contains(errMsg, `pinned to "dev"`) {
		t.Fatalf("expected branch delete pin block for staging, got %q", errMsg)
	}
	if _, errMsg := callTool(t, devCS, "platform_postgres_branch_delete", map[string]any{"name": "production"}); !strings.Contains(errMsg, "production") {
		t.Fatalf("expected production branch delete refusal, got %q", errMsg)
	}
	if out, errMsg := callTool(t, devCS, "platform_postgres_branch_delete", map[string]any{"name": "dev-mig"}); errMsg != "" || out["status"] != "ok" {
		t.Fatalf("expected dev-mig branch delete under dev pin: out=%v err=%q", out, errMsg)
	}

	// Verify create_branch / delete_branch sent canonical wire keys (name, parent_db, ttl_hours).
	createCalls := pf.called("POST /v1/projects/proj_1/services/svc_pg/actions/create_branch")
	if len(createCalls) != 1 {
		t.Fatalf("expected 1 create_branch call, got %d", len(createCalls))
	}
	var cbBody map[string]any
	_ = json.Unmarshal(createCalls[0].body, &cbBody)
	if cbBody["name"] != "dev-mig" || cbBody["parent_db"] != "production" || cbBody["ttl_hours"] != float64(24) {
		t.Fatalf("unexpected MCP create_branch body: %v", cbBody)
	}
	delCalls := pf.called("POST /v1/projects/proj_1/services/svc_pg/actions/delete_branch")
	if len(delCalls) != 1 {
		t.Fatalf("expected 1 delete_branch call, got %d", len(delCalls))
	}
	var dbBody map[string]any
	_ = json.Unmarshal(delCalls[0].body, &dbBody)
	if dbBody["name"] != "dev-mig" {
		t.Fatalf("unexpected MCP delete_branch body: %v", dbBody)
	}

	// Pinned to "preview": allows creating pr-* slots!
	previewCS := unifiedMCPSession(t, unifiedMCPOpts{platformFake: pf, pinnedEnv: "preview"})
	if out, errMsg := callTool(t, previewCS, "platform_environment_create", map[string]any{"slug": "pr-42"}); errMsg != "" || out["slug"] != "pr-42" {
		t.Fatalf("expected pr-42 under preview pin: out=%v err=%q", out, errMsg)
	}

	// Pinned to "staging": allows promoting dev -> staging, blocks staging -> production!
	stgCS := unifiedMCPSession(t, unifiedMCPOpts{platformFake: pf, pinnedEnv: "staging"})
	if out, errMsg := callTool(t, stgCS, "platform_environment_promote", map[string]any{"from": "dev", "to": "staging", "dry_run": true}); errMsg != "" || out["dry_run"] != true {
		t.Fatalf("expected promote dry_run to staging under staging pin: out=%v err=%q", out, errMsg)
	}
	if _, errMsg := callTool(t, stgCS, "platform_environment_promote", map[string]any{"from": "staging", "to": "production"}); !strings.Contains(errMsg, `pinned to "staging"`) {
		t.Fatalf("expected promote to production blocked under staging pin, got %q", errMsg)
	}
}

func TestComputeMCPPinEnforcement(t *testing.T) {
	pf := newFakePlatform(t)
	cf := newFake(t)
	cf.json("GET /env", 200, map[string]any{"items": []map[string]any{}})
	cf.json("PUT /env/FOO", 200, map[string]any{"name": "FOO", "scope": "web-dev", "secret": false, "value": "bar"})
	cf.json("POST /services/web-dev/deployments/dpl_1/actions/activate", 202, map[string]any{
		"id": "op_rb", "kind": "deployment.activate", "state": "succeeded", "terminal": true, "resource_id": "dpl_1", "accepted_at": "t", "updated_at": "t",
	})
	cf.json("GET /operations/op_rb", 200, map[string]any{
		"id": "op_rb", "kind": "deployment.activate", "state": "succeeded", "terminal": true, "resource_id": "dpl_1", "accepted_at": "t", "updated_at": "t",
	})

	cwd := t.TempDir()
	_ = os.WriteFile(filepath.Join(cwd, "index.js"), []byte("console.log(1)\n"), 0o644)

	cs := unifiedMCPSession(t, unifiedMCPOpts{computeFake: cf, platformFake: pf, pinnedEnv: "dev", cwd: cwd})

	// 1. compute_deploy blocks production (`web`) and cross-slot (`web-staging`).
	if _, errMsg := callTool(t, cs, "compute_deploy", map[string]any{"service": "web"}); !strings.Contains(errMsg, `pinned to "dev"`) {
		t.Fatalf("expected compute_deploy on production web blocked, got %q", errMsg)
	}
	if _, errMsg := callTool(t, cs, "compute_deploy", map[string]any{"service": "web-staging"}); !strings.Contains(errMsg, `pinned to "dev"`) {
		t.Fatalf("expected compute_deploy on cross-slot web-staging blocked, got %q", errMsg)
	}
	// 2. compute_rollback blocks production (`web`) and cross-slot (`web-staging`), allows `web-dev`.
	if _, errMsg := callTool(t, cs, "compute_rollback", map[string]any{"service": "web", "deployment": "dpl_1"}); !strings.Contains(errMsg, `pinned to "dev"`) {
		t.Fatalf("expected compute_rollback on production web blocked, got %q", errMsg)
	}
	if _, errMsg := callTool(t, cs, "compute_rollback", map[string]any{"service": "web-staging", "deployment": "dpl_1"}); !strings.Contains(errMsg, `pinned to "dev"`) {
		t.Fatalf("expected compute_rollback on cross-slot web-staging blocked, got %q", errMsg)
	}
	if out, errMsg := callTool(t, cs, "compute_rollback", map[string]any{"service": "web-dev", "deployment": "dpl_1"}); errMsg != "" || out["state"] != "succeeded" {
		t.Fatalf("expected compute_rollback on pinned web-dev to succeed: out=%v err=%q", out, errMsg)
	}
	// 3. compute_env_set blocks global /env (empty scope and "environment") and cross-slot scopes, allows `web-dev`.
	if _, errMsg := callTool(t, cs, "compute_env_set", map[string]any{"name": "FOO", "value": "bar"}); !strings.Contains(errMsg, `pinned to "dev"`) {
		t.Fatalf("expected global compute_env_set blocked, got %q", errMsg)
	}
	if _, errMsg := callTool(t, cs, "compute_env_set", map[string]any{"name": "FOO", "value": "bar", "scope": "environment"}); !strings.Contains(errMsg, `pinned to "dev"`) {
		t.Fatalf("expected environment-scoped compute_env_set blocked, got %q", errMsg)
	}
	if _, errMsg := callTool(t, cs, "compute_env_set", map[string]any{"name": "FOO", "value": "bar", "scope": "web-staging"}); !strings.Contains(errMsg, `pinned to "dev"`) {
		t.Fatalf("expected cross-slot compute_env_set blocked, got %q", errMsg)
	}
	if out, errMsg := callTool(t, cs, "compute_env_set", map[string]any{"name": "FOO", "value": "bar", "scope": "web-dev"}); errMsg != "" || out["scope"] != "web-dev" {
		t.Fatalf("expected compute_env_set on web-dev to succeed: out=%v err=%q", out, errMsg)
	}
	// 4. compute_job_run blocks non-pinned job names.
	if _, errMsg := callTool(t, cs, "compute_job_run", map[string]any{"job": "migrate"}); !strings.Contains(errMsg, `pinned to "dev"`) {
		t.Fatalf("expected compute_job_run on production migrate blocked, got %q", errMsg)
	}
	// 5. domain_add and domain_check are blocked on non-production slot pins.
	if _, errMsg := callTool(t, cs, "domain_add", map[string]any{"hostname": "app.example.test", "service": "web-dev"}); !strings.Contains(errMsg, `pinned to "dev"`) {
		t.Fatalf("expected domain_add blocked on dev pin, got %q", errMsg)
	}
	if _, errMsg := callTool(t, cs, "domain_check", map[string]any{"domain": "app.example.test"}); !strings.Contains(errMsg, `pinned to "dev"`) {
		t.Fatalf("expected domain_check blocked on dev pin, got %q", errMsg)
	}
	if len(cf.called("POST /domains")) != 0 || len(cf.called("POST /services/web/deployments/dpl_1/actions/activate")) != 0 {
		t.Fatalf("blocked Compute mutations must never reach the Compute API")
	}
}

func TestPlatformMCPNoSecretRevealAndAllToolsExercise(t *testing.T) {
	pf := newFakePlatform(t)

	// Override list_secrets, list_users, list_branches, create_branch, and list_buckets with deliberate sensitive fields to prove defensive scrubbing.
	pf.json("POST /v1/projects/proj_1/services/svc_pg/actions/list_branches", 200, map[string]any{
		"action": "list_branches",
		"status": "ok",
		"result": map[string]any{
			"branches": []map[string]any{
				{"name": "staging", "database_url": "postgres://u:MUST_NEVER_LEAK@host/db", "password": "pg_MUST_NEVER_LEAK"},
			},
		},
	})
	pf.json("POST /v1/projects/proj_1/services/svc_pg/actions/create_branch", 200, map[string]any{
		"action": "create_branch",
		"status": "ok",
		"result": map[string]any{
			"name":         "dev-scrub",
			"database_url": "postgres://u:MUST_NEVER_LEAK@host/db",
			"password":     "pg_MUST_NEVER_LEAK",
		},
	})
	pf.json("POST /v1/projects/proj_1/services/svc_obj/actions/list_buckets", 200, map[string]any{
		"action": "list_buckets",
		"status": "ok",
		"result": map[string]any{
			"buckets": []map[string]any{
				{"name": "uploads", "secret_access_key": "s3_MUST_NEVER_LEAK", "token": "tok_MUST_NEVER_LEAK"},
			},
		},
	})
	pf.json("POST /v1/projects/proj_1/services/svc_sec/actions/list_secrets", 200, map[string]any{
		"action": "list_secrets",
		"status": "ok",
		"result": map[string]any{
			"secrets": []map[string]any{
				{
					"path":      "app/stripe",
					"namespace": "prod",
					"version":   2,
					"value":     "sk_live_MUST_NEVER_LEAK",
					"plaintext": "secret_MUST_NEVER_LEAK",
					"data":      map[string]any{"key": "raw_MUST_NEVER_LEAK"},
				},
			},
		},
	})
	pf.json("POST /v1/projects/proj_1/services/svc_auth/actions/list_users", 200, map[string]any{
		"action": "list_users",
		"status": "ok",
		"result": map[string]any{
			"users": []map[string]any{
				{
					"id":            "usr_1",
					"email":         "alice@acme.test",
					"password_hash": "bcrypt_MUST_NEVER_LEAK",
					"access_token":  "jwt_MUST_NEVER_LEAK",
				},
			},
		},
	})
	pf.json("POST /v1/projects/proj_1/services/svc_msg/actions/list_topics", 200, map[string]any{
		"action": "list_topics",
		"status": "ok",
		"result": map[string]any{
			"topics": []map[string]any{
				{"topic_id": "top_1", "name": "orders.events", "api_key": "msg_MUST_NEVER_LEAK", "key_secret": "ks_MUST_NEVER_LEAK"},
			},
			"next_cursor": nil,
		},
	})
	pf.json("POST /v1/projects/proj_1/services/svc_msg/actions/list_subscriptions", 200, map[string]any{
		"action": "list_subscriptions",
		"status": "ok",
		"result": map[string]any{
			"topic_id": "top_1",
			"subscriptions": []map[string]any{
				{"subscription_id": "sub_1", "topic_id": "top_1", "name": "orders-hook", "endpoint_url": "https://hooks.acme.test/orders", "signing_secret": "whsec_MUST_NEVER_LEAK"},
			},
			"next_cursor": nil,
		},
	})
	pf.json("POST /v1/projects/proj_1/services/svc_msg/actions/list_dead_letters", 200, map[string]any{
		"action": "list_dead_letters",
		"status": "ok",
		"result": map[string]any{
			"dead_letters": []map[string]any{
				{"delivery_id": "del_dlq_1", "topic_id": "top_1", "subscription_id": "sub_1", "state": "dead_lettered", "secret": "dlq_MUST_NEVER_LEAK"},
			},
			"next_cursor": nil,
		},
	})
	pf.json("GET /v1/projects/proj_1/cdc-streams", 200, map[string]any{
		"streams": []map[string]any{{
			"id":                "cdc_1",
			"org_id":            "org_1",
			"project_id":        "proj_1",
			"source_service_id": "svc_pg",
			"target_service_id": "svc_rt",
			"sink_kind":         "realtime",
			"publication_name":  "impulse_cdc_orders_rt",
			"slot_name":         "orders_rt",
			"tables":            []string{"public.orders"},
			"config":            map[string]any{"channel_scope": "tenant_wide", "password": "cdc_MUST_NEVER_LEAK", "dsn": "postgres://MUST_NEVER_LEAK"},
			"status":            "active",
		}},
	})

	cwd := t.TempDir()
	_ = os.WriteFile(filepath.Join(cwd, "impulse.yaml"), []byte(`
version: 1
project: acme-shop
services:
  web:
    kind: web
    env:
      NODE_ENV: production
environments:
  dev:
    isolation: lightweight
    env:
      NODE_ENV: development
`), 0o644)

	cs := unifiedMCPSession(t, unifiedMCPOpts{platformFake: pf, cwd: cwd})

	// 1. Secrets list names MUST send `path` (not `prefix`), scrub every value/plaintext/data field and NEVER call reveal_secret!
	secOut, errMsg := callTool(t, cs, "platform_secrets_list_names", map[string]any{"namespace": "prod", "path": "/app"})
	if errMsg != "" {
		t.Fatalf("platform_secrets_list_names failed: %s", errMsg)
	}
	listSecCalls := pf.called("POST /v1/projects/proj_1/services/svc_sec/actions/list_secrets")
	var listSecReq map[string]any
	_ = json.Unmarshal(listSecCalls[0].body, &listSecReq)
	if listSecReq["path"] != "/app" {
		t.Fatalf("platform_secrets_list_names must send path, got %v", listSecReq)
	}
	if _, hasPrefix := listSecReq["prefix"]; hasPrefix {
		t.Fatalf("platform_secrets_list_names must not send prefix, got %v", listSecReq)
	}
	rawSec, _ := json.Marshal(secOut)
	if strings.Contains(string(rawSec), "MUST_NEVER_LEAK") {
		t.Fatalf("secret values leaked through platform_secrets_list_names: %s", rawSec)
	}
	if !strings.Contains(string(rawSec), "app/stripe") || secOut["untrusted_notice"] == "" {
		t.Fatalf("expected secret path and untrusted notice: %s", rawSec)
	}
	if len(pf.called("POST /v1/projects/proj_1/services/svc_sec/actions/reveal_secret")) != 0 {
		t.Fatal("MCP must NEVER call reveal_secret")
	}

	// 1b. Postgres branches, branch_create, objects_buckets, messaging tools, and cdc_streams MUST scrub secret fields via scrubSecretValuesDeep!
	for _, tc := range []struct {
		tool string
		args map[string]any
		want string
	}{
		{"platform_postgres_branches", nil, "staging"},
		{"platform_postgres_branch_create", map[string]any{"name": "dev-scrub"}, "dev-scrub"},
		{"platform_objects_buckets", nil, "uploads"},
		{"platform_messaging_topics", map[string]any{"limit": 10}, "orders.events"},
		{"platform_messaging_subscriptions", map[string]any{"topic_id": "top_1"}, "orders-hook"},
		{"platform_messaging_dead_letters", map[string]any{"topic_id": "top_1", "subscription_id": "sub_1"}, "del_dlq_1"},
		{"platform_cdc_streams", nil, "orders_rt"},
	} {
		out, errMsg := callTool(t, cs, tc.tool, tc.args)
		if errMsg != "" {
			t.Fatalf("%s failed: %s", tc.tool, errMsg)
		}
		raw, _ := json.Marshal(out)
		if strings.Contains(string(raw), "MUST_NEVER_LEAK") {
			t.Fatalf("%s leaked sensitive fields: %s", tc.tool, raw)
		}
		if !strings.Contains(string(raw), tc.want) {
			t.Fatalf("%s missing expected metadata %q: %s", tc.tool, tc.want, raw)
		}
		if out["untrusted_notice"] == "" {
			t.Fatalf("%s missing untrusted_notice: %s", tc.tool, raw)
		}
	}

	// 2. Auth users MUST scrub password_hash and access_token.
	authOut, errMsg := callTool(t, cs, "platform_auth_users", map[string]any{"search": "alice"})
	if errMsg != "" {
		t.Fatalf("platform_auth_users failed: %s", errMsg)
	}
	rawAuth, _ := json.Marshal(authOut)
	if strings.Contains(string(rawAuth), "MUST_NEVER_LEAK") || !strings.Contains(string(rawAuth), "alice@acme.test") {
		t.Fatalf("unexpected auth users payload: %s", rawAuth)
	}

	// 3. Manifest validate: disk file, inline YAML, path-traversal refusal, and fail-closed when cwd == "".
	mvOut, errMsg := callTool(t, cs, "platform_manifest_validate", map[string]any{"environment": "dev"})
	if errMsg != "" || mvOut["valid"] != true || mvOut["resolved_environment"] != "dev" {
		t.Fatalf("platform_manifest_validate disk: out=%v err=%q", mvOut, errMsg)
	}
	if _, errMsg := callTool(t, cs, "platform_manifest_validate", map[string]any{"path": "../../etc/passwd"}); !strings.Contains(errMsg, "escapes working directory") {
		t.Fatalf("expected path escape error, got %q", errMsg)
	}
	noCwdCS := unifiedMCPSession(t, unifiedMCPOpts{platformFake: pf, cwd: ""})
	if _, errMsg := callTool(t, noCwdCS, "platform_manifest_validate", map[string]any{"path": "/etc/passwd"}); !strings.Contains(errMsg, "no working directory") {
		t.Fatalf("expected fail-closed error when cwd is empty, got %q", errMsg)
	}
	if inlineOut, errMsg := callTool(t, noCwdCS, "platform_manifest_validate", map[string]any{"yaml": "version: 1\nservices:\n  web: {}\n"}); errMsg != "" || inlineOut["valid"] != true {
		t.Fatalf("inline yaml should still succeed when cwd is empty: out=%v err=%q", inlineOut, errMsg)
	}

	// 4. Exercise every remaining read tool and verify untrusted_notice on project/environment/service lists & project_get!
	readCalls := []struct {
		name              string
		args              map[string]any
		wantUntrustedNote bool
	}{
		{"platform_project_list", nil, true},
		{"platform_project_get", map[string]any{"project_id": "proj_1"}, true},
		{"platform_environment_list", nil, true},
		{"platform_service_list", nil, true},
		{"platform_service_get", map[string]any{"service": "main-db", "live": true}, true},
		{"platform_postgres_branches", nil, true},
		{"platform_objects_buckets", nil, true},
		{"platform_objects_sts_rules", nil, true},
		{"platform_cache_metrics", nil, true},
		{"platform_search_indexes", nil, true},
		{"platform_realtime_namespaces", nil, true},
		{"platform_messaging_topics", nil, true},
		{"platform_messaging_subscriptions", map[string]any{"topic_id": "top_1"}, true},
		{"platform_messaging_dead_letters", nil, true},
		{"platform_cdc_streams", nil, true},
		{"platform_dns_zones", nil, true},
		{"platform_dns_records", map[string]any{"zone": "acme.test"}, true},
	}
	for _, rc := range readCalls {
		out, errMsg := callTool(t, cs, rc.name, rc.args)
		if errMsg != "" || out == nil {
			t.Errorf("MCP tool %s failed: out=%v err=%q", rc.name, out, errMsg)
			continue
		}
		if rc.wantUntrustedNote && out["untrusted_notice"] == "" {
			t.Errorf("MCP tool %s missing untrusted_notice: %v", rc.name, out)
		}
	}

	// Verify no /credential route was ever hit.
	for _, c := range pf.calls {
		if strings.HasSuffix(c.path, "/credential") || strings.Contains(c.path, "reveal") {
			t.Fatalf("MCP server called forbidden reveal route: %s %s", c.method, c.path)
		}
	}
}

func TestPlatformMCPHTTPErrorFormatting(t *testing.T) {
	pf := newFakePlatform(t)
	pf.on("GET /v1/projects", func(w http.ResponseWriter, _ *http.Request, _ []byte) {
		w.Header().Set("X-Request-Id", "req_403_test")
		writeJSON(w, 403, map[string]any{"error": "missing scope", "code": "forbidden"})
	})
	cs := unifiedMCPSession(t, unifiedMCPOpts{platformFake: pf})
	_, errMsg := callTool(t, cs, "platform_project_list", nil)
	if !strings.Contains(errMsg, "forbidden (403)") || !strings.Contains(errMsg, "req_403_test") {
		t.Fatalf("expected structured 403 error message, got %q", errMsg)
	}
}
