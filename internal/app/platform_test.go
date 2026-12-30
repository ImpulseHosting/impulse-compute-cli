package app

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const testPlatformKey = "impk_test_platform_key_1234567890"

// newFakePlatform creates a fake Impulse Platform v1 API covering projects,
// environments, promotions, all 8 service types' actions, mail send, STS rules,
// secret sinks/exports, and Org DNS routes.
func newFakePlatform(t *testing.T) *fakeAPI {
	t.Helper()
	f := newFake(t)

	projects := []map[string]any{
		{"id": "proj_1", "org_id": "org_1", "name": "Acme Shop", "slug": "acme-shop", "status": "active"},
	}
	services := []map[string]any{
		{"id": "svc_pg", "project_id": "proj_1", "type": "postgres", "plan": "pg-pro", "name": "main-db", "status": "ready", "endpoint": "pg.internal:5432"},
		{"id": "svc_obj", "project_id": "proj_1", "type": "objects", "plan": "obj-pro", "name": "media", "status": "ready", "endpoint": "https://s3.example"},
		{"id": "svc_auth", "project_id": "proj_1", "type": "auth", "plan": "auth-pro", "name": "users", "status": "ready", "endpoint": "https://auth.example"},
		{"id": "svc_search", "project_id": "proj_1", "type": "search", "plan": "search-pro", "name": "catalog", "status": "ready", "endpoint": "https://search.example"},
		{"id": "svc_sec", "project_id": "proj_1", "type": "secrets", "plan": "sec-pro", "name": "vault", "status": "ready"},
		{"id": "svc_cache", "project_id": "proj_1", "type": "cache", "plan": "valkey-pro", "name": "sessions", "status": "ready", "endpoint": "valkey.internal:6379"},
		{"id": "svc_rt", "project_id": "proj_1", "type": "realtime", "plan": "rt-pro", "name": "live", "status": "ready", "endpoint": "wss://rt.example"},
		{"id": "svc_msg", "project_id": "proj_1", "type": "messaging", "plan": "msg-pro", "name": "events", "status": "ready", "endpoint": "https://msg.example"},
		{"id": "svc_mail", "project_id": "proj_1", "type": "mail", "plan": "mail-pro", "name": "mailer", "status": "ready"},
	}

	f.json("GET /v1/projects", 200, map[string]any{"projects": projects})
	f.json("GET /v1/projects/proj_1", 200, projects[0])
	f.json("GET /v1/projects/proj_1/services", 200, map[string]any{"services": services})
	for _, s := range services {
		sid := s["id"].(string)
		svcCopy := s
		f.json("GET /v1/projects/proj_1/services/"+sid, 200, svcCopy)
	}

	f.json("GET /v1/projects/proj_1/environments", 200, map[string]any{
		"environments": []map[string]any{
			{"id": "env_prod", "project_id": "proj_1", "slug": "production", "kind": "production", "isolation": "dedicated", "git_branch": "main", "status": "ready"},
			{"id": "env_stg", "project_id": "proj_1", "slug": "staging", "kind": "staging", "isolation": "lightweight", "git_branch": "staging", "status": "ready"},
		},
	})
	f.json("GET /v1/projects/proj_1/environments/staging", 200, map[string]any{
		"environment": map[string]any{
			"id": "env_stg", "project_id": "proj_1", "slug": "staging", "kind": "staging", "isolation": "lightweight", "git_branch": "staging", "status": "ready",
		},
		"resources": []map[string]any{
			{"id": "res_1", "environment_id": "env_stg", "project_id": "proj_1", "source_service_id": "svc_pg", "service_type": "postgres", "mode": "branch", "external_ref": "staging", "status": "ready"},
		},
	})
	f.on("POST /v1/projects/proj_1/environments", func(w http.ResponseWriter, _ *http.Request, body []byte) {
		var req map[string]any
		_ = json.Unmarshal(body, &req)
		for _, bad := range []string{"name", "branch", "branch_from"} {
			if _, exists := req[bad]; exists {
				writeJSON(w, 400, map[string]any{"error": "unknown field " + bad, "code": "invalid_input"})
				return
			}
		}
		writeJSON(w, 201, map[string]any{
			"environment": map[string]any{
				"id": "env_new", "project_id": "proj_1", "slug": req["slug"], "kind": req["kind"],
				"isolation": req["isolation"], "git_branch": req["git_branch"], "status": "ready",
			},
		})
	})
	f.on("DELETE /v1/projects/proj_1/environments/dev", func(w http.ResponseWriter, _ *http.Request, _ []byte) {
		w.WriteHeader(204)
	})

	for _, targetSlot := range []string{"production", "staging"} {
		targetSlot := targetSlot
		targetID := "env_" + targetSlot
		f.on("POST /v1/projects/proj_1/environments/"+targetSlot+"/promote", func(w http.ResponseWriter, _ *http.Request, body []byte) {
			var req map[string]any
			_ = json.Unmarshal(body, &req)
			for _, bad := range []string{"from", "to"} {
				if _, exists := req[bad]; exists {
					writeJSON(w, 400, map[string]any{"error": "unknown field " + bad, "code": "invalid_input"})
					return
				}
			}
			srcSlug, _ := req["source_environment"].(string)
			if dr, _ := req["dry_run"].(bool); dr {
				writeJSON(w, 200, map[string]any{
					"dry_run": true,
					"source_environment": map[string]any{
						"id": "env_" + srcSlug, "project_id": "proj_1", "slug": srcSlug, "isolation": "lightweight", "status": "ready",
					},
					"target_environment": map[string]any{
						"id": targetID, "project_id": "proj_1", "slug": targetSlot, "isolation": "lightweight", "status": "ready",
					},
					"diff": map[string]any{
						"source_slug": srcSlug, "target_slug": targetSlot, "service": req["service"], "requires_approval": false,
					},
				})
				return
			}
			writeJSON(w, 200, map[string]any{
				"promotion": map[string]any{
					"id": "prm_1", "project_id": "proj_1", "source_environment_id": "env_" + srcSlug, "target_environment_id": targetID,
					"service_name": req["service"], "artifact_ref": req["deployment_id"], "message": req["message"], "status": "succeeded",
				},
			})
		})
	}
	f.json("POST /v1/projects/proj_1/environments/production/promotions/prm_1/approve", 200, map[string]any{
		"promotion": map[string]any{
			"id": "prm_1", "project_id": "proj_1", "source_environment_id": "env_stg", "target_environment_id": "env_prod", "status": "succeeded",
		},
	})
	f.json("POST /v1/projects/proj_1/environments/production/promotions/prm_1/reject", 200, map[string]any{
		"promotion": map[string]any{
			"id": "prm_1", "project_id": "proj_1", "source_environment_id": "env_stg", "target_environment_id": "env_prod", "status": "rejected", "error_msg": "hold",
		},
	})

	// Generic action handler for all services.
	registerAction := func(sid string, actions ...string) {
		for _, act := range actions {
			act := act
			f.on("POST /v1/projects/proj_1/services/"+sid+"/actions/"+act, func(w http.ResponseWriter, _ *http.Request, body []byte) {
				var req map[string]any
				_ = json.Unmarshal(body, &req)
				writeJSON(w, 200, map[string]any{
					"action":  act,
					"status":  "ok",
					"message": act + " completed",
					"result":  map[string]any{"echo": req, "ok": true},
				})
			})
		}
	}
	registerAction("svc_pg", "service_health", "list_backups", "backup_now", "list_branches", "create_branch", "delete_branch",
		"list_ip_allowlist", "add_ip", "remove_ip", "list_extensions", "enable_extension", "disable_extension",
		"queries_running", "query_stats", "query_cancel", "query_terminate", "postgres_logs")
	registerAction("svc_obj", "service_health", "list_buckets", "create_bucket", "delete_bucket", "list_objects", "prepare_object_upload", "prepare_object_download", "list_access_keys", "usage_history")
	registerAction("svc_auth", "service_health", "list_users", "create_user", "ban_user", "unban_user", "list_sessions", "get_role_config", "get_usage")
	registerAction("svc_search", "service_health", "list_indexes", "create_index", "delete_index", "query", "list_tasks", "get_task", "list_snapshots", "create_snapshot")
	registerAction("svc_sec", "service_health", "list_namespaces", "list_secrets", "put_secret", "reveal_secret", "delete_secret")
	registerAction("svc_cache", "service_health", "get_config", "get_metrics", "list_ip_allowlist", "add_ip", "remove_ip", "flush_cache", "list_snapshots", "create_snapshot", "restore_snapshot")
	registerAction("svc_rt", "service_health", "get_usage", "list_namespaces", "create_namespace", "list_channels", "get_presence", "publish_message", "mint_test_token")
	registerAction("svc_msg", "service_health", "get_usage", "list_topics", "create_topic", "update_topic", "delete_topic",
		"list_subscriptions", "create_subscription", "delete_subscription", "publish_message",
		"list_deliveries", "list_dead_letters", "redrive_dead_letters",
		"list_https_keys", "create_https_key", "revoke_https_key",
		"list_native_credentials", "create_native_credential", "revoke_native_credential")
	registerAction("svc_mail", "get_usage", "list_domains", "add_domain", "list_suppressions", "add_suppression", "remove_suppression", "get_queue_summary", "list_queue")

	f.json("POST /v1/projects/proj_1/services/svc_mail/mail/send", 200, map[string]any{"id": "msg_42", "accepted": true})
	f.json("GET /v1/projects/proj_1/services/svc_obj/sts-rules", 200, map[string]any{
		"rules": []map[string]any{{"id": "rule_1", "name": "avatars", "bucket": "public", "prefix_template": "users/${jwt.sub}/", "access": "read_write", "max_ttl_seconds": 900, "enabled": true}},
	})
	f.json("GET /v1/projects/proj_1/secret-sinks", 200, map[string]any{
		"sinks": []map[string]any{{"target_service_id": "svc_sec", "name": "vault", "status": "ready", "eligible": true}},
	})
	f.json("GET /v1/projects/proj_1/secret-exports", 200, map[string]any{
		"exports": []map[string]any{{
			"id": "exp_1", "project_id": "proj_1", "source_service_id": "svc_pg", "source_kind": "database_url",
			"target_service_id": "svc_sec", "destination_path": "app/db", "destination_field": "url", "state": "succeeded",
		}},
	})
	f.on("POST /v1/projects/proj_1/secret-exports", func(w http.ResponseWriter, r *http.Request, body []byte) {
		if r.Header.Get("Idempotency-Key") == "" {
			writeJSON(w, 400, map[string]any{"error": "missing Idempotency-Key"})
			return
		}
		var req map[string]any
		_ = json.Unmarshal(body, &req)
		dest, _ := req["destination"].(map[string]any)
		writeJSON(w, 202, map[string]any{
			"export": map[string]any{
				"id": "exp_1", "project_id": "proj_1", "source_service_id": req["source_service_id"],
				"source_kind": req["source_kind"], "target_service_id": req["target_service_id"],
				"destination_path": dest["path"], "destination_field": dest["field"], "state": "pending",
			},
		})
	})

	f.json("GET /v1/dns/zones", 200, map[string]any{
		"zones": []map[string]any{{"id": "zone_1", "org_id": "org_1", "name": "acme.test", "authority": "platform", "ns_status": "verified", "vanity_nameservers": []string{"ns1.impulse.host"}}},
	})
	f.json("GET /v1/dns/zones/zone_1/records", 200, map[string]any{
		"records": []map[string]any{{"id": "rec_1", "type": "A", "host": "@", "value": "203.0.113.10", "ttl": 300}},
	})
	f.on("POST /v1/dns/zones/zone_1/records", func(w http.ResponseWriter, _ *http.Request, body []byte) {
		var req map[string]any
		_ = json.Unmarshal(body, &req)
		writeJSON(w, 200, map[string]any{"id": "rec_2", "type": req["type"], "host": req["host"], "value": req["value"], "ttl": req["ttl"]})
	})
	f.json("DELETE /v1/dns/zones/zone_1/records/rec_2", 200, map[string]any{"deleted": true})

	f.json("GET /v1/projects/proj_1/cdc-streams", 200, map[string]any{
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
			"config":            map[string]any{"channel_scope": "tenant_wide"},
			"status":            "active",
		}},
	})
	f.on("POST /v1/projects/proj_1/cdc-streams", func(w http.ResponseWriter, _ *http.Request, body []byte) {
		var req map[string]any
		_ = json.Unmarshal(body, &req)
		slot, _ := req["slot_name"].(string)
		pub, _ := req["publication_name"].(string)
		if pub == "" {
			pub = "impulse_cdc_" + slot
		}
		writeJSON(w, 201, map[string]any{
			"id":                "cdc_2",
			"org_id":            "org_1",
			"project_id":        "proj_1",
			"source_service_id": req["source_service_id"],
			"target_service_id": req["target_service_id"],
			"sink_kind":         req["sink_kind"],
			"publication_name":  pub,
			"slot_name":         slot,
			"tables":            req["tables"],
			"config":            req["config"],
			"status":            "pending",
		})
	})
	f.on("DELETE /v1/projects/proj_1/cdc-streams/cdc_2", func(w http.ResponseWriter, _ *http.Request, _ []byte) {
		w.WriteHeader(204)
	})

	return f
}

func TestDualProfilesAndCloudShellPreWired(t *testing.T) {
	pf := newFakePlatform(t)
	cf := newFake(t)
	cf.json("GET /environment", 200, testEnvironment)
	cf.json("GET /services", 200, map[string]any{"items": []map[string]any{{"id": "srv_1", "name": "web", "kind": "http", "state": "active"}}})

	// 1. Dual profile login (Compute + Platform) stored cleanly without leaking keys into config.json.
	home := t.TempDir()
	baseEnv := map[string]string{"HOME": home}
	if r := cli(t, baseEnv, goodKey+"\n", "login", "--api", cf.URL, "--profile", "work"); r.code != 0 {
		t.Fatalf("compute login failed: %+v", r)
	}
	if r := cli(t, baseEnv, testPlatformKey+"\n", "login", "--platform", "--platform-api", pf.URL, "--profile", "work", "--env", "staging"); r.code != 0 {
		t.Fatalf("platform login failed: %+v", r)
	}
	cfgBytes, err := os.ReadFile(filepath.Join(home, ".config", "impulse-compute", "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(cfgBytes, []byte(goodKey)) || bytes.Contains(cfgBytes, []byte(testPlatformKey)) {
		t.Fatalf("secrets leaked into config.json: %s", cfgBytes)
	}
	if r := cli(t, baseEnv, "", "projects", "use", "acme-shop", "--profile", "work"); r.code != 0 || !strings.Contains(r.stdout, "acme-shop (proj_1)") {
		t.Fatalf("projects use failed: %+v", r)
	}
	if r := cli(t, baseEnv, "", "status", "--profile", "work"); r.code != 0 || !strings.Contains(r.stdout, "Acme Shop") || !strings.Contains(r.stdout, "main-db") {
		t.Fatalf("status via profile failed: %+v", r)
	}
	// Logout removes both Compute and Platform keys.
	if r := cli(t, baseEnv, "", "logout", "--profile", "work"); r.code != 0 {
		t.Fatalf("logout failed: %+v", r)
	}
	if r := cli(t, baseEnv, "", "projects", "list", "--profile", "work"); r.code != exitUsage {
		t.Fatalf("expected exitUsage after logout, got %+v", r)
	}

	// 2. Pre-wired CloudShell mode: IMPULSE_PLATFORM_API_KEY + COMPUTE_API_KEY in env, zero login needed.
	csEnv := map[string]string{
		"XDG_CONFIG_HOME":          t.TempDir(),
		"COMPUTE_API_KEY":          goodKey,
		"COMPUTE_API_URL":          cf.URL,
		"IMPULSE_PLATFORM_API_KEY": testPlatformKey,
		"IMPULSE_PLATFORM_API_URL": pf.URL,
		"IMPULSE_PROJECT_ID":       "proj_1",
		"IMPULSE_ENV":              "staging",
	}
	var out, errb bytes.Buffer
	code := Main(context.Background(), Env{
		Program: "impulse",
		Args:    []string{"status", "--json"},
		Stdin:   strings.NewReader(""),
		Stdout:  &out,
		Stderr:  &errb,
		Getenv:  func(k string) string { return csEnv[k] },
		Version: "1.2.3",
	})
	if code != 0 {
		t.Fatalf("CloudShell impulse status failed: code=%d stderr=%s", code, errb.String())
	}
	var statusPayload map[string]any
	if err := json.Unmarshal(out.Bytes(), &statusPayload); err != nil {
		t.Fatalf("parse status JSON: %v\n%s", err, out.String())
	}
	if statusPayload["cloudshell"] != true || statusPayload["environment_slot"] != "staging" {
		t.Fatalf("unexpected CloudShell status: %+v", statusPayload)
	}
	if r := cli(t, csEnv, "", "whoami"); r.code != 0 || !strings.Contains(r.stdout, "CloudShell pre-wired") {
		t.Fatalf("CloudShell whoami: %+v", r)
	}
}

func TestUnifiedPlatformCommandsAndAliases(t *testing.T) {
	pf := newFakePlatform(t)
	env := map[string]string{
		"XDG_CONFIG_HOME":          t.TempDir(),
		"IMPULSE_PLATFORM_API_KEY": testPlatformKey,
		"IMPULSE_PLATFORM_API_URL": pf.URL,
		"IMPULSE_PROJECT_ID":       "proj_1",
	}

	// Projects + Environments (and `envs` alias) + Promote.
	cases := [][]string{
		{"projects", "list"},
		{"projects", "get"},
		{"environments", "list"},
		{"envs", "list"},
		{"envs", "get", "staging"},
		{"environments", "create", "dev", "--isolation", "lightweight", "--branch", "dev", "--branch-from", "production", "--ttl-hours", "24"},
		{"environments", "delete", "dev", "--yes"},
		{"promote", "staging", "production", "--service", "web", "--deployment", "dpl_1", "--dry-run", "--message", "release"},
		{"promote", "--approve", "prm_1", "--message", "ship it"},
		{"promote", "--reject", "prm_1", "--message", "hold"},
		// Postgres (and `db` alias)
		{"postgres", "health"},
		{"db", "backups"},
		{"db", "backup", "--label", "pre-mig"},
		{"db", "branches"},
		{"db", "branch-create", "pr-42", "--from", "production", "--ttl-hours", "48"},
		{"db", "branch-delete", "pr-42"},
		{"db", "allowlist"},
		{"db", "allowlist", "--add", "203.0.113.0/24", "--label", "office"},
		{"db", "allowlist", "--remove", "203.0.113.0/24"},
		{"db", "extensions"},
		{"db", "extensions", "--enable", "pgvector"},
		{"db", "extensions", "--disable", "pgvector"},
		{"db", "queries"},
		{"db", "queries", "--stats"},
		{"db", "queries", "--cancel", "123"},
		{"db", "queries", "--terminate", "456"},
		{"db", "logs", "--lines", "50"},
		{"db", "action", "service_health"},
		// Objects
		{"objects", "health"},
		{"objects", "buckets"},
		{"objects", "bucket-create", "assets"},
		{"objects", "bucket-delete", "assets"},
		{"objects", "ls", "public", "--prefix", "avatars/", "--limit", "25", "--continuation-token", "tok_1"},
		{"objects", "presign-upload", "public", "avatars/a.png", "--expires-in", "300"},
		{"objects", "presign-download", "public", "avatars/a.png", "--expires-in", "120"},
		{"objects", "keys"},
		{"objects", "sts-rules"},
		{"objects", "usage"},
		{"objects", "action", "service_health"},
		// Auth
		{"auth", "health"},
		{"auth", "users", "--search", "alice", "--page", "1", "--per-page", "10"},
		{"auth", "user-ban", "usr_1"},
		{"auth", "user-unban", "usr_1"},
		{"auth", "sessions", "--user", "usr_1"},
		{"auth", "roles"},
		{"auth", "usage"},
		{"auth", "action", "service_health"},
		// Search
		{"search", "health"},
		{"search", "indexes"},
		{"search", "index-create", "products"},
		{"search", "index-delete", "products"},
		{"search", "query", "products", "shoes", "--limit", "10", "--offset", "5"},
		{"search", "tasks"},
		{"search", "tasks", "--id", "task_1"},
		{"search", "snapshots"},
		{"search", "snapshots", "--create"},
		{"search", "action", "service_health"},
		// Vault (Customer Secrets)
		{"vault", "health"},
		{"vault", "namespaces"},
		{"vault", "ls", "--namespace", "app", "--path", "/db"},
		{"vault", "get", "/app/stripe", "api_key"},
		{"vault", "rm", "/app/stripe", "api_key"},
		{"vault", "exports"},
		{"vault", "exports", "--list"},
		{"vault", "exports", "--create", "--source-service", "svc_pg", "--source-kind", "database_url", "--path", "app/db", "--field", "url"},
		{"vault", "action", "service_health"},
		// Cache
		{"cache", "health"},
		{"cache", "config"},
		{"cache", "metrics"},
		{"cache", "allowlist"},
		{"cache", "allowlist", "--add", "198.51.100.1/32", "--label", "ci"},
		{"cache", "allowlist", "--remove", "198.51.100.1/32"},
		{"cache", "flush", "--yes"},
		{"cache", "snapshots"},
		{"cache", "snapshots", "--create"},
		{"cache", "snapshots", "--restore", "snap_1"},
		{"cache", "action", "service_health"},
		// Realtime
		{"realtime", "health"},
		{"realtime", "usage"},
		{"realtime", "namespaces"},
		{"realtime", "namespace-create", "chat", "--presence", "--history-size", "50", "--history-ttl", "5m"},
		{"realtime", "channels", "--pattern", "chat:*"},
		{"realtime", "presence", "chat:lobby"},
		{"realtime", "publish", "chat:lobby", "--data", `{"msg":"hi"}`},
		{"realtime", "mint-token", "--subject", "usr_1", "--channel", "chat:lobby", "--ttl", "600"},
		{"realtime", "action", "service_health"},
		// Messaging (and `messaging` alias)
		{"messages", "health"},
		{"messaging", "usage", "--range", "7d"},
		{"messages", "topics", "--limit", "25", "--cursor", "cur_1"},
		{"messages", "topic-create", "orders.events", "--description", "Order events", "--retention-max-age", "24h", "--retention-max-bytes", "1048576"},
		{"messages", "topic-delete", "top_1"},
		{"messages", "subscriptions", "top_1", "--limit", "10", "--cursor", "cur_2"},
		{"messages", "subscription-create", "top_1", "webhook-orders", "https://hooks.acme.test/orders", "--metadata-filter", `{"env":"prod"}`, "--max-attempts", "5", "--timeout", "15", "--idempotency-key", "idem-sub-1"},
		{"messages", "subscription-delete", "sub_1"},
		{"messages", "publish", "top_1", "--data", `{"order_id":42}`, "--content-type", "application/json", "--metadata", `{"env":"prod"}`, "--idempotency-key", "idem-pub-1"},
		{"messages", "deliveries", "--topic", "top_1", "--subscription", "sub_1", "--state", "delivered", "--limit", "50", "--cursor", "cur_3"},
		{"messages", "dlq", "--topic", "top_1", "--subscription", "sub_1", "--limit", "20", "--cursor", "cur_4"},
		{"messages", "redrive", "sub_1", "--delivery-ids", "del_1,del_2", "--limit", "100", "--idempotency-key", "idem-redrive-1"},
		{"messages", "keys", "--include-revoked"},
		{"messages", "keys", "--create", "ci-publisher", "--permissions", "messaging:publish,messaging:read", "--idempotency-key", "idem-key-1"},
		{"messages", "keys", "--revoke", "key_1", "--idempotency-key", "idem-rev-1"},
		{"messages", "action", "list_native_credentials", "--data", `{"include_terminal":true}`},
		// CDC streams
		{"cdc", "list"},
		{"cdc", "create", "--source", "main-db", "--target", "live", "--sink", "realtime", "--slot", "orders_rt", "--publication", "impulse_cdc_orders_rt", "--tables", "public.orders,public.items", "--config", `{"channel_scope":"owner_column","owner_column":"user_id","allowed_columns":["id","status"]}`},
		{"cdc", "create", "--source", "main-db", "--target", "live", "--sink", "realtime", "--tables", "public.orders,public.items"},
		{"cdc", "create", "--source", "main-db", "--sink", "search", "--tables", "catalog.products"},
		{"cdc", "delete", "cdc_2"},
		// Mail
		{"mail", "usage"},
		{"mail", "domains"},
		{"mail", "domain-add", "mail.acme.test"},
		{"mail", "suppressions"},
		{"mail", "suppressions", "--add", "bounce@example.test", "--reason", "hard_bounce"},
		{"mail", "suppressions", "--add", "manual@example.test", "--kind", "manual"},
		{"mail", "suppressions", "--remove", "bounce@example.test"},
		{"mail", "queue"},
		{"mail", "queue", "--list"},
		{"mail", "send", "--from", "noreply@acme.test", "--to", "user@example.test", "--subject", "Welcome", "--text", "Hello"},
		{"mail", "action", "get_usage"},
		// DNS (domain-name lookup + zone ID + clearing --note "")
		{"dns", "zones"},
		{"dns", "records", "acme.test"},
		{"dns", "set", "acme.test", "TXT", "_verify", "tok123", "--ttl", "300"},
		{"dns", "set", "acme.test", "TXT", "_verify", "tok123", "--note", ""},
		{"dns", "rm", "zone_1", "rec_2"},
		// Generic action escape hatch (by alias, type, and ID)
		{"action", "db", "list_backups"},
		{"action", "vault", "list_namespaces"},
		{"action", "messages", "service_health"},
		{"action", "svc_cache", "get_metrics", "--data", `{}`},
	}

	for _, args := range cases {
		r := cli(t, env, "", args...)
		if r.code != 0 {
			t.Errorf("command %v failed (code %d): stdout=%q stderr=%q", args, r.code, r.stdout, r.stderr)
		}
	}

	// Secret / password stdin flows.
	if r := cli(t, env, "super-secret-value\n", "vault", "set", "/app/stripe", "api_key", "--namespace", "prod", "--comment", "prod key"); r.code != 0 {
		t.Fatalf("vault set failed: %+v", r)
	}
	if r := cli(t, env, "P@ssw0rd123\n", "auth", "user-create", "alice@acme.test", "--name", "Alice", "--password-stdin"); r.code != 0 {
		t.Fatalf("auth user-create failed: %+v", r)
	}

	// Assert canonical wire payloads for every fixed CLI action!
	assertActionPayload := func(methodPath string, callIdx int, want map[string]any, forbidKeys ...string) {
		t.Helper()
		calls := pf.called(methodPath)
		if callIdx >= len(calls) {
			t.Fatalf("%s: expected call index %d, got %d calls", methodPath, callIdx, len(calls))
		}
		var got map[string]any
		if err := json.Unmarshal(calls[callIdx].body, &got); err != nil {
			t.Fatalf("%s: decode body: %v", methodPath, err)
		}
		for k, v := range want {
			if got[k] != v {
				t.Errorf("%s[%d]: field %q = %#v, want %#v (full body=%v)", methodPath, callIdx, k, got[k], v, got)
			}
		}
		for _, fk := range forbidKeys {
			if _, exists := got[fk]; exists {
				t.Errorf("%s[%d]: forbidden legacy key %q sent in body=%v", methodPath, callIdx, fk, got)
			}
		}
	}

	assertActionPayload("POST /v1/projects/proj_1/services/svc_pg/actions/create_branch", 0, map[string]any{"name": "pr-42", "parent_db": "production", "ttl_hours": float64(48)}, "branch", "source_branch")
	assertActionPayload("POST /v1/projects/proj_1/services/svc_pg/actions/delete_branch", 0, map[string]any{"name": "pr-42"}, "branch")
	assertActionPayload("POST /v1/projects/proj_1/services/svc_pg/actions/add_ip", 0, map[string]any{"ip_address": "203.0.113.0/24", "ip_label": "office"}, "cidr", "label")
	assertActionPayload("POST /v1/projects/proj_1/services/svc_pg/actions/remove_ip", 0, map[string]any{"ip_address": "203.0.113.0/24"}, "cidr")
	assertActionPayload("POST /v1/projects/proj_1/services/svc_pg/actions/enable_extension", 0, map[string]any{"extension_name": "pgvector"}, "extension")
	assertActionPayload("POST /v1/projects/proj_1/services/svc_pg/actions/disable_extension", 0, map[string]any{"extension_name": "pgvector"}, "extension")
	assertActionPayload("POST /v1/projects/proj_1/services/svc_obj/actions/create_bucket", 0, map[string]any{"name": "assets"}, "bucket")
	assertActionPayload("POST /v1/projects/proj_1/services/svc_obj/actions/list_objects", 0, map[string]any{"bucket": "public", "prefix": "avatars/", "limit": float64(25), "continuation_token": "tok_1"}, "cursor", "max_keys")
	assertActionPayload("POST /v1/projects/proj_1/services/svc_obj/actions/prepare_object_upload", 0, map[string]any{"bucket": "public", "object_key": "avatars/a.png", "expires_in": float64(300)}, "key")
	assertActionPayload("POST /v1/projects/proj_1/services/svc_obj/actions/prepare_object_download", 0, map[string]any{"bucket": "public", "object_key": "avatars/a.png", "expires_in": float64(120)}, "key")
	assertActionPayload("POST /v1/projects/proj_1/services/svc_search/actions/create_index", 0, map[string]any{"name": "products"}, "uid", "primary_key")
	assertActionPayload("POST /v1/projects/proj_1/services/svc_search/actions/delete_index", 0, map[string]any{"name": "products"}, "uid")
	assertActionPayload("POST /v1/projects/proj_1/services/svc_search/actions/query", 0, map[string]any{"index": "products", "query": "shoes", "limit": float64(10), "offset": float64(5)}, "q", "filter")
	assertActionPayload("POST /v1/projects/proj_1/services/svc_sec/actions/list_secrets", 0, map[string]any{"namespace": "app", "path": "/db"}, "prefix")
	assertActionPayload("POST /v1/projects/proj_1/services/svc_sec/actions/put_secret", 0, map[string]any{"namespace": "prod", "path": "/app/stripe", "key": "api_key", "value": "super-secret-value", "comment": "prod key"}, "data")
	assertActionPayload("POST /v1/projects/proj_1/services/svc_sec/actions/reveal_secret", 0, map[string]any{"path": "/app/stripe", "key": "api_key"})
	assertActionPayload("POST /v1/projects/proj_1/services/svc_sec/actions/delete_secret", 0, map[string]any{"path": "/app/stripe", "key": "api_key"})
	assertActionPayload("POST /v1/projects/proj_1/services/svc_cache/actions/add_ip", 0, map[string]any{"ip_address": "198.51.100.1/32", "ip_label": "ci"}, "cidr", "label")
	assertActionPayload("POST /v1/projects/proj_1/services/svc_cache/actions/remove_ip", 0, map[string]any{"ip_address": "198.51.100.1/32"}, "cidr")
	assertActionPayload("POST /v1/projects/proj_1/services/svc_cache/actions/flush_cache", 0, map[string]any{"confirm": true})
	assertActionPayload("POST /v1/projects/proj_1/services/svc_cache/actions/restore_snapshot", 0, map[string]any{"snapshot_id": "snap_1", "confirm": true})
	assertActionPayload("POST /v1/projects/proj_1/services/svc_rt/actions/create_namespace", 0, map[string]any{"name": "chat", "history_ttl_seconds": float64(300)}, "history_ttl")
	assertActionPayload("POST /v1/projects/proj_1/services/svc_rt/actions/mint_test_token", 0, map[string]any{"subject": "usr_1", "channel": "chat:lobby", "ttl_seconds": float64(600)}, "sub", "channels")
	assertActionPayload("POST /v1/projects/proj_1/services/svc_mail/actions/add_suppression", 0, map[string]any{"email": "bounce@example.test", "kind": "bounce"}, "reason")
	assertActionPayload("POST /v1/projects/proj_1/services/svc_mail/actions/add_suppression", 1, map[string]any{"email": "manual@example.test", "kind": "manual"}, "reason")
	assertActionPayload("POST /v1/projects/proj_1/services/svc_auth/actions/create_user", 0, map[string]any{"email": "alice@acme.test", "full_name": "Alice"}, "name")
	assertActionPayload("POST /v1/projects/proj_1/services/svc_auth/actions/ban_user", 0, map[string]any{"user_id": "usr_1"}, "reason", "duration")

	// Assert Messaging action payloads match PlatformAutomation.php keys 100%!
	assertActionPayload("POST /v1/projects/proj_1/services/svc_msg/actions/get_usage", 0, map[string]any{"range": "7d"})
	assertActionPayload("POST /v1/projects/proj_1/services/svc_msg/actions/list_topics", 0, map[string]any{"limit": float64(25), "cursor": "cur_1"})
	assertActionPayload("POST /v1/projects/proj_1/services/svc_msg/actions/create_topic", 0, map[string]any{
		"name": "orders.events", "description": "Order events", "retention_max_age_seconds": float64(86400), "retention_max_bytes": float64(1048576),
	})
	assertActionPayload("POST /v1/projects/proj_1/services/svc_msg/actions/delete_topic", 0, map[string]any{"topic_id": "top_1"})
	assertActionPayload("POST /v1/projects/proj_1/services/svc_msg/actions/list_subscriptions", 0, map[string]any{"topic_id": "top_1", "limit": float64(10), "cursor": "cur_2"})
	assertActionPayload("POST /v1/projects/proj_1/services/svc_msg/actions/create_subscription", 0, map[string]any{
		"topic_id": "top_1", "name": "webhook-orders", "endpoint_url": "https://hooks.acme.test/orders",
		"max_attempts": float64(5), "timeout_seconds": float64(15), "idempotency_key": "idem-sub-1",
	})
	assertActionPayload("POST /v1/projects/proj_1/services/svc_msg/actions/delete_subscription", 0, map[string]any{"subscription_id": "sub_1"})
	assertActionPayload("POST /v1/projects/proj_1/services/svc_msg/actions/publish_message", 0, map[string]any{
		"topic_id": "top_1", "content_type": "application/json", "idempotency_key": "idem-pub-1",
	})
	assertActionPayload("POST /v1/projects/proj_1/services/svc_msg/actions/list_deliveries", 0, map[string]any{
		"topic_id": "top_1", "subscription_id": "sub_1", "state": "delivered", "limit": float64(50), "cursor": "cur_3",
	})
	assertActionPayload("POST /v1/projects/proj_1/services/svc_msg/actions/list_dead_letters", 0, map[string]any{
		"topic_id": "top_1", "subscription_id": "sub_1", "limit": float64(20), "cursor": "cur_4",
	})
	assertActionPayload("POST /v1/projects/proj_1/services/svc_msg/actions/redrive_dead_letters", 0, map[string]any{
		"subscription_id": "sub_1", "limit": float64(100), "idempotency_key": "idem-redrive-1",
	})
	assertActionPayload("POST /v1/projects/proj_1/services/svc_msg/actions/list_https_keys", 0, map[string]any{"include_revoked": true})
	assertActionPayload("POST /v1/projects/proj_1/services/svc_msg/actions/create_https_key", 0, map[string]any{
		"label": "ci-publisher", "idempotency_key": "idem-key-1",
	})
	assertActionPayload("POST /v1/projects/proj_1/services/svc_msg/actions/revoke_https_key", 0, map[string]any{
		"key_id": "key_1", "idempotency_key": "idem-rev-1",
	})

	// Assert CDC stream create payload matches cdc.go keys 100% and defaults to canonical impulse_<sink>_cdc_<slug> slot naming!
	assertActionPayload("POST /v1/projects/proj_1/cdc-streams", 0, map[string]any{
		"source_service_id": "svc_pg",
		"target_service_id": "svc_rt",
		"sink_kind":         "realtime",
		"publication_name":  "impulse_cdc_orders_rt",
		"slot_name":         "orders_rt",
	})
	assertActionPayload("POST /v1/projects/proj_1/cdc-streams", 1, map[string]any{
		"source_service_id": "svc_pg",
		"target_service_id": "svc_rt",
		"sink_kind":         "realtime",
		"slot_name":         "impulse_realtime_cdc_orders",
	})
	assertActionPayload("POST /v1/projects/proj_1/cdc-streams", 2, map[string]any{
		"source_service_id": "svc_pg",
		"target_service_id": "svc_search",
		"sink_kind":         "search",
		"slot_name":         "impulse_search_cdc_catalog_products",
	})

	// Assert DNS set --note "" sets update_note=true while omitted --note leaves update_note unset.
	dnsCalls := pf.called("POST /v1/dns/zones/zone_1/records")
	if len(dnsCalls) != 2 {
		t.Fatalf("expected 2 DNS upsert calls, got %d", len(dnsCalls))
	}
	var dns0, dns1 map[string]any
	_ = json.Unmarshal(dnsCalls[0].body, &dns0)
	_ = json.Unmarshal(dnsCalls[1].body, &dns1)
	if dns0["update_note"] == true {
		t.Fatalf("omitted --note must not set update_note=true: %v", dns0)
	}
	if dns1["update_note"] != true {
		t.Fatalf("--note \"\" must set update_note=true to clear existing note: %v", dns1)
	}

	// Verify IMPULSE_API_KEY / IMPULSE_API_URL fallback aliases work in profiles.go!
	aliasEnv := map[string]string{
		"XDG_CONFIG_HOME":    t.TempDir(),
		"IMPULSE_API_KEY":    testPlatformKey,
		"IMPULSE_API_URL":    pf.URL,
		"IMPULSE_PROJECT_ID": "proj_1",
	}
	if r := cli(t, aliasEnv, "", "projects", "list"); r.code != 0 || !strings.Contains(r.stdout, "acme-shop") {
		t.Fatalf("IMPULSE_API_KEY/IMPULSE_API_URL fallback failed: %+v", r)
	}

	// Safety guards: cannot delete production, cannot flush cache without --yes, cannot shell without DATABASE_URL.
	if r := cli(t, env, "", "environments", "delete", "production", "--yes"); r.code != exitUsage {
		t.Fatalf("expected refusal deleting production: %+v", r)
	}
	if r := cli(t, env, "", "cache", "flush"); r.code != exitUsage {
		t.Fatalf("expected --yes requirement for cache flush: %+v", r)
	}
	if r := cli(t, env, "", "postgres", "shell"); r.code != exitUsage || !strings.Contains(r.stderr, "DATABASE_URL") {
		t.Fatalf("expected DATABASE_URL usage error for postgres shell: %+v", r)
	}
	if r := cli(t, env, "", "promote", "staging", "staging"); r.code != exitUsage {
		t.Fatalf("expected same-slot promote refusal: %+v", r)
	}
	if r := cli(t, env, "", "messages", "subscription-create", "top_1", "bad-hook", "http://insecure.example/hook"); r.code != exitUsage {
		t.Fatalf("expected https:// requirement for subscription-create: %+v", r)
	}
	if r := cli(t, env, "", "messages", "publish", "top_1"); r.code != exitUsage {
		t.Fatalf("expected --data or --text requirement for messages publish: %+v", r)
	}
	if r := cli(t, env, "", "messages", "keys", "--create", "k1", "--revoke", "key_1"); r.code != exitUsage {
		t.Fatalf("expected mutual exclusion on messages keys --create/--revoke: %+v", r)
	}
	if r := cli(t, env, "", "cdc", "create", "--sink", "postgres", "--slot", "s1", "--tables", "orders"); r.code != exitUsage {
		t.Fatalf("expected invalid --sink refusal for cdc create: %+v", r)
	}
}

func TestDeployAndDevEnvironmentSlotResolution(t *testing.T) {
	f := newFake(t)
	blobs := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		w.WriteHeader(200)
	}))
	t.Cleanup(blobs.Close)

	createdServices := map[string]map[string]any{}
	setEnvs := map[string]map[string]string{}

	f.json("POST /uploads", 201, map[string]any{
		"id": "upl_1", "put_url": blobs.URL + "/b/upl_1", "put_headers": map[string]string{}, "expires_at": "t",
	})
	f.on("POST /services", func(w http.ResponseWriter, _ *http.Request, body []byte) {
		var req map[string]any
		_ = json.Unmarshal(body, &req)
		name, _ := req["name"].(string)
		createdServices[name] = req
		writeJSON(w, 201, map[string]any{"id": "srv_" + name, "name": name, "kind": "http", "state": "active", "revision": "1", "created_at": "t"})
	})
	for _, svc := range []string{"web", "web-staging", "web-pr-42", "web-ded"} {
		svc := svc
		f.on("GET /services/"+svc, func(w http.ResponseWriter, _ *http.Request, _ []byte) {
			if _, ok := createdServices[svc]; !ok {
				problem(w, 404, "resource_not_found")
				return
			}
			writeJSON(w, 200, map[string]any{"id": "srv_" + svc, "name": svc, "kind": "http", "state": "active", "revision": "1", "created_at": "t", "url": "https://" + svc + ".app.example"})
		})
		f.json("POST /services/"+svc+"/deployments", 202, map[string]any{
			"id": "op_1", "kind": "deployment.create", "state": "queued", "terminal": false, "resource_id": "dpl_1", "accepted_at": "t", "updated_at": "t",
		})
		f.json("GET /services/"+svc+"/deployments/dpl_1", 200, map[string]any{"id": "dpl_1", "service": svc, "state": "active", "created_at": "t"})
	}
	f.json("GET /operations/op_1", 200, map[string]any{
		"id": "op_1", "kind": "deployment.create", "state": "succeeded", "terminal": true, "resource_id": "dpl_1", "accepted_at": "t", "updated_at": "t",
	})
	for _, k := range []string{"NODE_ENV", "LOG_LEVEL", "FEATURE_FLAG", "IMPULSE_ENV"} {
		k := k
		f.on("PUT /env/"+k, func(w http.ResponseWriter, r *http.Request, body []byte) {
			var req struct{ Value string }
			_ = json.Unmarshal(body, &req)
			scope := r.URL.Query().Get("scope")
			if setEnvs[scope] == nil {
				setEnvs[scope] = map[string]string{}
			}
			setEnvs[scope][k] = req.Value
			writeJSON(w, 200, map[string]any{"name": k, "scope": scope, "secret": false, "value": req.Value})
		})
	}
	f.json("GET /env", 200, map[string]any{"items": []map[string]any{}})
	f.json("GET /bindings", 200, map[string]any{
		"items": []map[string]any{
			{"name": "db", "service_type": "postgres", "credential_mode": "proxied", "env_names": []string{"DATABASE_URL"}},
			{"name": "media", "service_type": "objects", "credential_mode": "per_workload", "env_names": []string{"S3_BUCKET"}},
			{"name": "blobs", "service_type": "storage", "credential_mode": "per_workload", "env_names": []string{"S3_BLOBS"}},
		},
	})

	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "server.js"), []byte("console.log('ok')\n"), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "impulse.yaml"), []byte(`
version: 1
project: shop
services:
  web:
    kind: web
    command: "node server.js"
    scaling:
      min: 2
      max: 6
    bindings:
      - db
      - binding: media
        prefix: uploads/
      - blobs
    env:
      NODE_ENV: production
      LOG_LEVEL: warn
      IMPULSE_ENV: production
environments:
  staging:
    isolation: lightweight
    env:
      NODE_ENV: staging
      LOG_LEVEL: debug
    services:
      web:
        scaling:
          min: 0
          max: 2
        env:
          FEATURE_FLAG: beta
  ded:
    isolation: dedicated
  preview:
    isolation: lightweight
    env:
      NODE_ENV: preview
      LOG_LEVEL: trace
    services:
      web:
        scaling:
          min: 0
          max: 1
`), 0o644)

	env := map[string]string{"COMPUTE_API_KEY": goodKey, "COMPUTE_API_URL": f.URL, "HOME": t.TempDir()}

	// 1. deploy --env staging creates `web-staging`, applies `env/staging/...` ONLY to storage/objects bindings (NEVER Postgres `db`!), and merges env vars.
	r := cli(t, env, "", "deploy", dir, "--create", "--env", "staging")
	if r.code != 0 || !strings.Contains(r.stdout, "https://web-staging.app.example") {
		t.Fatalf("deploy --env staging failed: %+v", r)
	}
	sc := createdServices["web-staging"]
	if sc == nil {
		t.Fatalf("expected service web-staging to be created, got %v", createdServices)
	}
	bindings, _ := sc["bindings"].([]any)
	if len(bindings) != 3 {
		t.Fatalf("expected 3 bindings on web-staging, got %v", bindings)
	}
	b0, _ := bindings[0].(map[string]any)
	b1, _ := bindings[1].(map[string]any)
	b2, _ := bindings[2].(map[string]any)
	if _, hasPrefix := b0["prefix"]; hasPrefix {
		t.Fatalf("Postgres binding must NEVER receive a storage prefix, got b0=%v", b0)
	}
	if b1["prefix"] != "env/staging/uploads/" || b2["prefix"] != "env/staging/" {
		t.Fatalf("expected env/staging/ prefixes ONLY on storage/objects bindings, got b1=%v b2=%v", b1, b2)
	}
	if setEnvs["web-staging"]["NODE_ENV"] != "staging" || setEnvs["web-staging"]["LOG_LEVEL"] != "debug" || setEnvs["web-staging"]["FEATURE_FLAG"] != "beta" {
		t.Fatalf("unexpected merged staging env vars: %+v", setEnvs["web-staging"])
	}

	// 2. Client-side isolation: dedicated in impulse.yaml MUST fail closed to web-ded without Platform confirmation or --dedicated!
	r = cli(t, env, "", "deploy", dir, "--create", "--env", "ded")
	if r.code != 0 || !strings.Contains(r.stdout, "https://web-ded.app.example") {
		t.Fatalf("deploy --env ded should fail closed to web-ded: %+v", r)
	}
	if createdServices["web-ded"] == nil || createdServices["web"] != nil {
		t.Fatalf("expected fail-closed web-ded creation (never web), got %v", createdServices)
	}

	// 3. When Platform GetEnvironment confirms isolation=dedicated AND run_service_id, dropping -ded to target `web` is allowed!
	pf := newFakePlatform(t)
	pf.json("GET /v1/projects/proj_1/environments/ded", 200, map[string]any{
		"environment": map[string]any{
			"id": "env_ded", "project_id": "proj_1", "slug": "ded", "kind": "custom",
			"isolation": "dedicated", "run_service_id": "svc_run_ded", "status": "ready",
		},
		"resources": []map[string]any{},
	})
	dedEnv := map[string]string{
		"COMPUTE_API_KEY":          goodKey,
		"COMPUTE_API_URL":          f.URL,
		"IMPULSE_PLATFORM_API_KEY": testPlatformKey,
		"IMPULSE_PLATFORM_API_URL": pf.URL,
		"IMPULSE_PROJECT_ID":       "proj_1",
		"HOME":                     t.TempDir(),
	}
	r = cli(t, dedEnv, "", "deploy", dir, "--create", "--env", "ded")
	if r.code != 0 || !strings.Contains(r.stdout, "https://web.app.example") {
		t.Fatalf("Platform-confirmed dedicated deploy failed: %+v", r)
	}
	if createdServices["web"] == nil {
		t.Fatalf("expected dedicated service web to be created after Platform confirmation, got %v", createdServices)
	}

	// 4. deploy with IMPULSE_ENV=pr-42 falls back to preview spec and creates `web-pr-42`.
	prEnv := map[string]string{"COMPUTE_API_KEY": goodKey, "COMPUTE_API_URL": f.URL, "HOME": t.TempDir(), "IMPULSE_ENV": "pr-42"}
	r = cli(t, prEnv, "", "deploy", dir, "--create")
	if r.code != 0 || !strings.Contains(r.stdout, "https://web-pr-42.app.example") {
		t.Fatalf("deploy IMPULSE_ENV=pr-42 failed: %+v", r)
	}
	if setEnvs["web-pr-42"]["NODE_ENV"] != "preview" || setEnvs["web-pr-42"]["LOG_LEVEL"] != "trace" {
		t.Fatalf("unexpected preview env vars: %+v", setEnvs["web-pr-42"])
	}

	// 5. dev --env staging enforces IMPULSE_ENV=staging AFTER merging spec.Env (spec.Env had IMPULSE_ENV: production!).
	r = cli(t, env, "", "run", "--file", filepath.Join(dir, "impulse.yaml"), "--env", "staging", "--", "sh", "-c", `printf "%s" "$IMPULSE_ENV"`)
	if r.code != 0 || r.stdout != "staging" {
		t.Fatalf("run --env staging allowed spec.Env to overwrite IMPULSE_ENV: code=%d stdout=%q stderr=%q", r.code, r.stdout, r.stderr)
	}

	// 6. dev --env staging --dry-run --json resolves slot overrides and targets web-staging scope.
	r = cli(t, env, "", "dev", "--file", filepath.Join(dir, "impulse.yaml"), "--env", "staging", "--dry-run", "--json")
	if r.code != 0 {
		t.Fatalf("dev --env staging --dry-run failed: %+v", r)
	}
	var devOut map[string]any
	if err := json.Unmarshal([]byte(r.stdout), &devOut); err != nil {
		t.Fatalf("decode dev dry-run JSON: %v\n%s", err, r.stdout)
	}
	if devOut["environment"] != "staging" || devOut["target_service"] != "web-staging" || devOut["scope"] != "web-staging" {
		t.Fatalf("unexpected dev dry-run slot metadata: %+v", devOut)
	}

	// 7. Invalid --env slug refused cleanly.
	if bad := cli(t, env, "", "deploy", dir, "--env", "INVALID_SLOT"); bad.code != exitUsage {
		t.Fatalf("expected exitUsage for invalid --env slot, got %+v", bad)
	}
}
