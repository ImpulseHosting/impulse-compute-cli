package platform

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestCheckBaseURL(t *testing.T) {
	for _, ok := range []string{
		"https://api.impulse.host",
		"http://127.0.0.1:8080",
		"http://localhost:8080",
		"http://[::1]:9000",
	} {
		if err := CheckBaseURL(ok); err != nil {
			t.Errorf("CheckBaseURL(%q) = %v, want nil", ok, err)
		}
	}
	for _, bad := range []string{
		"http://api.impulse.host",
		"ftp://api.impulse.host",
		"not-a-url",
	} {
		if err := CheckBaseURL(bad); err == nil {
			t.Errorf("CheckBaseURL(%q) = nil, want error", bad)
		}
	}
}

func TestClientRetriesAndHeaders(t *testing.T) {
	origBackoff := backoffBase
	backoffBase = time.Millisecond
	t.Cleanup(func() { backoffBase = origBackoff })

	var attempts atomic.Int32
	var seenReqIDs []string
	var seenIdems []string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer impk_test" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"unauthorized"}`))
			return
		}
		seenReqIDs = append(seenReqIDs, r.Header.Get("X-Request-Id"))
		seenIdems = append(seenIdems, r.Header.Get("Idempotency-Key"))
		if attempts.Add(1) < 3 {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"error":"temporarily unavailable","code":"service_unavailable"}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(ActionResponse{
			Action: "service_health",
			Status: "ok",
			Result: map[string]any{"healthy": true},
		})
	}))
	defer srv.Close()

	c, err := New(WithAPIKey("impk_test"), WithBaseURL(srv.URL), WithMaxRetries(2))
	if err != nil {
		t.Fatal(err)
	}
	res, err := c.InvokeAction(context.Background(), "proj_1", "svc_1", "service_health", nil)
	if err != nil {
		t.Fatalf("InvokeAction failed: %v", err)
	}
	if res.Status != "ok" || attempts.Load() != 3 {
		t.Fatalf("unexpected result=%+v attempts=%d", res, attempts.Load())
	}
	if seenReqIDs[0] == "" || seenReqIDs[0] != seenReqIDs[2] {
		t.Fatalf("X-Request-Id not stable across retries: %v", seenReqIDs)
	}
	if seenIdems[0] == "" || seenIdems[0] != seenIdems[2] {
		t.Fatalf("Idempotency-Key not stable across retries: %v", seenIdems)
	}
}

func TestClientEndpointsAndErrors(t *testing.T) {
	var createEnvReq map[string]any
	var promoteReq map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.Method + " " + r.URL.Path {
		case "GET /v1/projects":
			_ = json.NewEncoder(w).Encode(map[string]any{"projects": []Project{{ID: "proj_1", Slug: "acme", Name: "Acme", OrgID: "org_1", Status: "active"}}})
		case "GET /v1/projects/proj_1":
			_ = json.NewEncoder(w).Encode(Project{ID: "proj_1", Slug: "acme", Name: "Acme", OrgID: "org_1", Status: "active"})
		case "GET /v1/projects/proj_1/services":
			_ = json.NewEncoder(w).Encode(map[string]any{"services": []Service{{ID: "svc_pg", ProjectID: "proj_1", Type: "postgres", Name: "main-db", Status: "ready"}}})
		case "GET /v1/projects/proj_1/services/svc_pg":
			_ = json.NewEncoder(w).Encode(Service{ID: "svc_pg", ProjectID: "proj_1", Type: "postgres", Name: "main-db", Status: "ready"})
		case "POST /v1/projects/proj_1/services/svc_mail/mail/send":
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "msg_1", "accepted": true})
		case "GET /v1/projects/proj_1/environments":
			_ = json.NewEncoder(w).Encode(map[string]any{"environments": []Environment{{ID: "env_prod", ProjectID: "proj_1", Slug: "production", Kind: "production", Isolation: "dedicated", Status: "ready"}}})
		case "GET /v1/projects/proj_1/environments/staging":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"environment": Environment{ID: "env_stg", ProjectID: "proj_1", Slug: "staging", Kind: "staging", Isolation: "lightweight", GitBranch: "staging", Status: "ready"},
				"resources": []EnvironmentResource{
					{ID: "res_1", EnvironmentID: "env_stg", ProjectID: "proj_1", SourceServiceID: "svc_pg", ServiceType: "postgres", Mode: "branch", ExternalRef: "staging", Status: "ready"},
				},
			})
		case "POST /v1/projects/proj_1/environments":
			_ = json.NewDecoder(r.Body).Decode(&createEnvReq)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"environment": Environment{ID: "env_dev", ProjectID: "proj_1", Slug: "dev", Kind: "dev", Isolation: "lightweight", GitBranch: "dev", Status: "ready"},
			})
		case "DELETE /v1/projects/proj_1/environments/dev":
			w.WriteHeader(http.StatusNoContent)
		case "POST /v1/projects/proj_1/environments/production/promote":
			promoteReq = map[string]any{}
			_ = json.NewDecoder(r.Body).Decode(&promoteReq)
			if dr, _ := promoteReq["dry_run"].(bool); dr {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"dry_run":            true,
					"source_environment": Environment{ID: "env_stg", ProjectID: "proj_1", Slug: "staging", Isolation: "lightweight", Status: "ready"},
					"target_environment": Environment{ID: "env_prod", ProjectID: "proj_1", Slug: "production", Isolation: "dedicated", Status: "ready"},
					"diff":               map[string]any{"source_slug": "staging", "target_slug": "production", "requires_approval": true},
				})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"promotion": Promotion{ID: "prm_1", ProjectID: "proj_1", SourceEnvironmentID: "env_stg", TargetEnvironmentID: "env_prod", ServiceName: "web", Status: "pending_approval"},
			})
		case "POST /v1/projects/proj_1/environments/production/promotions/prm_1/approve":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"promotion": Promotion{ID: "prm_1", ProjectID: "proj_1", SourceEnvironmentID: "env_stg", TargetEnvironmentID: "env_prod", Status: "succeeded"},
			})
		case "POST /v1/projects/proj_1/environments/production/promotions/prm_1/reject":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"promotion": Promotion{ID: "prm_1", ProjectID: "proj_1", SourceEnvironmentID: "env_stg", TargetEnvironmentID: "env_prod", Status: "rejected", ErrorMsg: "hold"},
			})
		case "GET /v1/dns/zones":
			_ = json.NewEncoder(w).Encode(map[string]any{"zones": []DNSZone{{ID: "z_1", Name: "example.com", NSStatus: "verified"}}})
		case "GET /v1/dns/zones/z_1/records":
			_ = json.NewEncoder(w).Encode(map[string]any{"records": []DNSRecord{{ID: "r_1", Type: "A", Host: "@", Value: "203.0.113.1", TTL: 300}}})
		case "POST /v1/dns/zones/z_1/records":
			_ = json.NewEncoder(w).Encode(DNSRecord{ID: "r_2", Type: "TXT", Host: "_verify", Value: "ok", TTL: 300})
		case "DELETE /v1/dns/zones/z_1/records/r_2":
			_ = json.NewEncoder(w).Encode(map[string]any{"deleted": true})
		case "GET /v1/projects/proj_1/services/svc_obj/sts-rules":
			_ = json.NewEncoder(w).Encode(map[string]any{"rules": []ObjectsSTSRule{{ID: "rule_1", Name: "avatars", Bucket: "public", PrefixTemplate: "users/${jwt.sub}/", Access: "read_write", Enabled: true}}})
		case "GET /v1/projects/proj_1/secret-sinks":
			_ = json.NewEncoder(w).Encode(map[string]any{"sinks": []SecretSink{{TargetServiceID: "svc_sec", Name: "vault", Status: "ready", Eligible: true}}})
		case "GET /v1/projects/proj_1/secret-exports":
			_ = json.NewEncoder(w).Encode(map[string]any{"exports": []SecretExport{{ID: "exp_1", ProjectID: "proj_1", State: "succeeded"}}})
		case "POST /v1/projects/proj_1/secret-exports":
			if r.Header.Get("Idempotency-Key") == "" {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"error":"Idempotency-Key header is required","code":"invalid_input"}`))
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"export": SecretExport{ID: "exp_1", ProjectID: "proj_1", State: "pending"}})
		case "GET /v1/projects/proj_1/cdc-streams":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"streams": []CDCStream{{
					ID:              "cdc_1",
					OrgID:           "org_1",
					ProjectID:       "proj_1",
					SourceServiceID: "svc_pg",
					TargetServiceID: "svc_rt",
					SinkKind:        "realtime",
					PublicationName: "impulse_cdc_orders_rt",
					SlotName:        "orders_rt",
					Tables:          []string{"public.orders"},
					Config:          map[string]any{"channel_scope": "tenant_wide"},
					Status:          "active",
				}},
			})
		case "POST /v1/projects/proj_1/cdc-streams":
			var req CreateCDCStreamRequest
			_ = json.NewDecoder(r.Body).Decode(&req)
			pub := req.PublicationName
			if pub == "" {
				pub = "impulse_cdc_" + req.SlotName
			}
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(CDCStream{
				ID:              "cdc_2",
				OrgID:           "org_1",
				ProjectID:       "proj_1",
				SourceServiceID: req.SourceServiceID,
				TargetServiceID: req.TargetServiceID,
				SinkKind:        req.SinkKind,
				PublicationName: pub,
				SlotName:        req.SlotName,
				Tables:          req.Tables,
				Config:          req.Config,
				Status:          "pending",
			})
		case "DELETE /v1/projects/proj_1/cdc-streams/cdc_2":
			w.WriteHeader(http.StatusNoContent)
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":"not found","code":"not_found"}`))
		}
	}))
	defer srv.Close()

	c, err := New(WithAPIKey("impk_test"), WithBaseURL(srv.URL), WithMaxRetries(0))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	if projs, err := c.ListProjects(ctx); err != nil || len(projs) != 1 || projs[0].Slug != "acme" {
		t.Fatalf("ListProjects: %v %+v", err, projs)
	}
	if p, err := c.GetProject(ctx, "proj_1"); err != nil || p.ID != "proj_1" {
		t.Fatalf("GetProject: %v %+v", err, p)
	}
	if svcs, err := c.ListServices(ctx, "proj_1"); err != nil || len(svcs) != 1 {
		t.Fatalf("ListServices: %v %+v", err, svcs)
	}
	if svc, err := c.GetService(ctx, "proj_1", "svc_pg", true); err != nil || svc.ID != "svc_pg" {
		t.Fatalf("GetService: %v %+v", err, svc)
	}
	if mailRes, err := c.SendMail(ctx, "proj_1", "svc_mail", MailSendRequest{From: "a@b.com", To: []string{"c@d.com"}, Subject: "Hi", Text: "Hello"}); err != nil || mailRes["id"] != "msg_1" {
		t.Fatalf("SendMail: %v %+v", err, mailRes)
	}
	if envs, err := c.ListEnvironments(ctx, "proj_1"); err != nil || len(envs) != 1 {
		t.Fatalf("ListEnvironments: %v %+v", err, envs)
	}
	if env, err := c.GetEnvironment(ctx, "proj_1", "staging"); err != nil || env.Slug != "staging" || env.GitBranch != "staging" || len(env.Resources) != 1 || env.Resources[0].Mode != "branch" {
		t.Fatalf("GetEnvironment: %v %+v", err, env)
	}
	if env, err := c.CreateEnvironment(ctx, "proj_1", CreateEnvironmentRequest{
		Slug: "dev", Kind: "dev", Isolation: "lightweight", SourceEnvironment: "production", BranchDatabase: true, GitBranch: "dev",
	}); err != nil || env.Slug != "dev" || env.ID != "env_dev" {
		t.Fatalf("CreateEnvironment: %v %+v", err, env)
	}
	if _, bad := createEnvReq["name"]; bad {
		t.Fatalf("CreateEnvironment must not send name: %v", createEnvReq)
	}
	if _, bad := createEnvReq["branch"]; bad {
		t.Fatalf("CreateEnvironment must not send branch: %v", createEnvReq)
	}
	if _, bad := createEnvReq["branch_from"]; bad {
		t.Fatalf("CreateEnvironment must not send branch_from: %v", createEnvReq)
	}
	if createEnvReq["git_branch"] != "dev" || createEnvReq["source_environment"] != "production" || createEnvReq["branch_database"] != true {
		t.Fatalf("CreateEnvironment request mismatch: %v", createEnvReq)
	}
	if err := c.DeleteEnvironment(ctx, "proj_1", "dev"); err != nil {
		t.Fatalf("DeleteEnvironment: %v", err)
	}
	if prm, err := c.PromoteEnvironment(ctx, "proj_1", "production", PromoteEnvironmentRequest{SourceEnvironment: "staging", Service: "web"}); err != nil || prm.ID != "prm_1" || prm.ServiceName != "web" {
		t.Fatalf("PromoteEnvironment: %v %+v", err, prm)
	}
	if _, bad := promoteReq["from"]; bad {
		t.Fatalf("PromoteEnvironment must not send from: %v", promoteReq)
	}
	if _, bad := promoteReq["to"]; bad {
		t.Fatalf("PromoteEnvironment must not send to: %v", promoteReq)
	}
	if promoteReq["source_environment"] != "staging" {
		t.Fatalf("PromoteEnvironment request mismatch: %v", promoteReq)
	}
	if dry, err := c.PromoteEnvironment(ctx, "proj_1", "production", PromoteEnvironmentRequest{SourceEnvironment: "staging", DryRun: true}); err != nil || !dry.DryRun || dry.SourceEnvironment == nil || dry.TargetEnvironment == nil || dry.Diff["requires_approval"] != true {
		t.Fatalf("PromoteEnvironment dry_run: %v %+v", err, dry)
	}
	if prm, err := c.ApprovePromotion(ctx, "proj_1", "production", "prm_1", "lgtm"); err != nil || prm.Status != "succeeded" {
		t.Fatalf("ApprovePromotion: %v %+v", err, prm)
	}
	if prm, err := c.RejectPromotion(ctx, "proj_1", "production", "prm_1", "hold"); err != nil || prm.Status != "rejected" || prm.ErrorMsg != "hold" {
		t.Fatalf("RejectPromotion: %v %+v", err, prm)
	}
	if zones, err := c.ListDNSZones(ctx, ""); err != nil || len(zones) != 1 {
		t.Fatalf("ListDNSZones: %v %+v", err, zones)
	}
	if recs, err := c.ListDNSRecords(ctx, "z_1", ""); err != nil || len(recs) != 1 {
		t.Fatalf("ListDNSRecords: %v %+v", err, recs)
	}
	if rec, err := c.UpsertDNSRecord(ctx, "z_1", "", DNSRecordMutation{Type: "TXT", Host: "_verify", Value: "ok"}); err != nil || rec.ID != "r_2" {
		t.Fatalf("UpsertDNSRecord: %v %+v", err, rec)
	}
	if err := c.DeleteDNSRecord(ctx, "z_1", "r_2", "", false); err != nil {
		t.Fatalf("DeleteDNSRecord: %v", err)
	}
	if rules, err := c.ListObjectsSTSRules(ctx, "proj_1", "svc_obj"); err != nil || len(rules) != 1 {
		t.Fatalf("ListObjectsSTSRules: %v %+v", err, rules)
	}
	if sinks, err := c.ListSecretSinks(ctx, "proj_1"); err != nil || len(sinks) != 1 {
		t.Fatalf("ListSecretSinks: %v %+v", err, sinks)
	}
	if exports, err := c.ListSecretExports(ctx, "proj_1"); err != nil || len(exports) != 1 || exports[0].ID != "exp_1" {
		t.Fatalf("ListSecretExports: %v %+v", err, exports)
	}
	if exp, err := c.CreateSecretExport(ctx, "proj_1", CreateSecretExportRequest{
		SourceServiceID: "svc_pg", SourceKind: "database_url", TargetServiceID: "svc_sec",
		Destination: SecretExportDestination{Path: "app/db", Field: "url"}, Mode: "create",
	}); err != nil || exp.ID != "exp_1" || exp.State != "pending" {
		t.Fatalf("CreateSecretExport: %v %+v", err, exp)
	}
	if streams, err := c.ListCDCStreams(ctx, "proj_1"); err != nil || len(streams) != 1 || streams[0].SlotName != "orders_rt" {
		t.Fatalf("ListCDCStreams: %v %+v", err, streams)
	}
	if createdStream, err := c.CreateCDCStream(ctx, "proj_1", CreateCDCStreamRequest{
		SourceServiceID: "svc_pg",
		TargetServiceID: "svc_rt",
		SinkKind:        "realtime",
		SlotName:        "orders_rt",
		Tables:          []string{"public.orders"},
		Config:          map[string]any{"channel_scope": "owner_column", "owner_column": "user_id"},
	}); err != nil || createdStream.ID != "cdc_2" || createdStream.PublicationName != "impulse_cdc_orders_rt" {
		t.Fatalf("CreateCDCStream: %v %+v", err, createdStream)
	}
	if err := c.DeleteCDCStream(ctx, "proj_1", "cdc_2"); err != nil {
		t.Fatalf("DeleteCDCStream: %v", err)
	}

	_, err = c.GetProject(ctx, "missing")
	var apiErr *Error
	if !errors.As(err, &apiErr) || apiErr.Status != 404 || !strings.Contains(apiErr.Error(), "not_found") {
		t.Fatalf("expected 404 Error, got %v", err)
	}
}

func TestEnvVarFallbackAliases(t *testing.T) {
	t.Setenv("IMPULSE_PLATFORM_API_KEY", "")
	t.Setenv("IMPULSE_PLATFORM_API_URL", "")
	t.Setenv("IMPULSE_API_KEY", "impk_alias_key")
	t.Setenv("IMPULSE_API_URL", "https://alias.impulse.test/")

	c, err := New()
	if err != nil {
		t.Fatalf("New with IMPULSE_API_* fallback failed: %v", err)
	}
	if c.BaseURL() != "https://alias.impulse.test" {
		t.Fatalf("BaseURL = %q, want https://alias.impulse.test", c.BaseURL())
	}
}
