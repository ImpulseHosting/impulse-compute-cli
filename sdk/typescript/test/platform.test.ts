import assert from "node:assert/strict";
import { describe, it } from "node:test";

import {
  DEFAULT_PLATFORM_BASE_URL,
  Impulse,
  ImpulseComputeError,
  ImpulsePlatform,
  Platform,
  PlatformConnectionError,
  PlatformError,
  VERSION,
  checkPlatformBaseUrl,
} from "../src/index.js";
import type { PlatformClientOptions } from "../src/index.js";
import { empty, hanging, json, problem, sandboxInfo, scripted, streamed } from "./support.js";

const BASE = "https://api.impulse.test";
const PROJ = "11111111-1111-1111-1111-111111111111";
const SVC = "22222222-2222-2222-2222-222222222222";
const ENV_ID = "33333333-3333-3333-3333-333333333333";

function platformClient(fetch: typeof globalThis.fetch, extra: Partial<PlatformClientOptions> = {}): Platform {
  return new Platform({ apiKey: "impk_test_secret", baseUrl: BASE, fetch, ...extra });
}

function platformError(status: number, error: string, code?: string, headers: Record<string, string> = {}): Response {
  const body = code ? { error, code } : { error };
  return json(status, body, headers);
}

const sampleProject = {
  id: PROJ,
  org_id: "org_1",
  name: "Acme App",
  slug: "acme-app",
  status: "active",
};

const sampleEnv = {
  id: ENV_ID,
  org_id: "org_1",
  project_id: PROJ,
  slug: "staging",
  kind: "staging",
  isolation: "lightweight",
  status: "ready",
  require_approval: false,
  created_at: "2026-12-28T10:00:00Z",
  updated_at: "2026-12-28T10:00:00Z",
};

const sampleService = {
  id: SVC,
  project_id: PROJ,
  type: "postgres",
  plan: "starter",
  name: "main-db",
  status: "ready",
  endpoint: "pg.impulse.test:5432/main",
  capabilities: {
    live: { enabled: true },
    reveal_credential: { enabled: true },
    rotate_credential: { enabled: true },
    suspend: { enabled: true },
    unsuspend: { enabled: false, reason: "not_suspended" },
    delete: { enabled: true },
    actions: [{ name: "list_branches", label: "List database branches", enabled: true, scopes: ["service:read"] }],
  },
};

describe("Platform transport, URL safety, retries and errors", () => {
  it("validates HTTPS and loopback base URLs and rejects plain http for remote hosts", () => {
    assert.equal(DEFAULT_PLATFORM_BASE_URL, "https://api.impulse.host");
    assert.equal(checkPlatformBaseUrl("https://api.impulse.host///"), "https://api.impulse.host");
    assert.equal(checkPlatformBaseUrl("http://localhost:8080/"), "http://localhost:8080");
    assert.equal(checkPlatformBaseUrl("http://127.0.0.1:8080"), "http://127.0.0.1:8080");
    assert.equal(checkPlatformBaseUrl("http://[::1]:8080"), "http://[::1]:8080");
    assert.throws(() => checkPlatformBaseUrl("http://api.impulse.host"), /plain http/);
    assert.throws(() => checkPlatformBaseUrl("ftp://api.impulse.host"), /must use https/);
    assert.throws(() => checkPlatformBaseUrl("not-a-url"), /invalid Platform base URL/);
  });

  it("sends Bearer impk_*, X-Request-Id, User-Agent, and restricts auto Idempotency-Key & POST retries to guaranteed-idempotent paths (B-M3)", async () => {
    const s = scripted(
      json(200, { projects: [sampleProject] }),
      json(201, sampleProject),
      platformError(503, "temporarily unavailable", undefined, { "Retry-After": "0" }),
      platformError(503, "temporarily unavailable", undefined, { "Retry-After": "0" }),
      json(201, { token: "impk_new", key: { key_id: "k1", org_id: "org_1", audience: "platform", scopes: ["project:read"], created_at: "2026-12-28T10:00:00Z" } }),
      platformError(503, "temporarily unavailable", undefined, { "Retry-After": "0" }),
      json(202, {
        export: {
          id: "exp_retry",
          org_id: "org_1",
          project_id: PROJ,
          source_service_id: SVC,
          source_kind: "database_url",
          source_generation: 1,
          target_service_id: "svc_sec",
          destination_path: "app/db",
          destination_field: "url",
          mode: "create",
          state: "pending",
          attempt_count: 0,
          created_at: "2026-12-28T10:00:00Z",
          updated_at: "2026-12-28T10:00:00Z",
        },
      }),
      platformError(503, "temporarily unavailable", undefined, { "Retry-After": "0" }),
      json(202, { id: "msg_retry", status: "queued" }),
      platformError(503, "temporarily unavailable", undefined, { "Retry-After": "0" }),
    );
    const p = platformClient(s.fetch, { headers: { "X-Impulse-Actor": "ops@acme.test" }, maxRetries: 2 });

    const list = await p.projects.list();
    assert.equal(list.length, 1);
    const created = await p.projects.create({ name: "Acme App", slug: "acme-app" });
    assert.equal(created.id, PROJ);

    // Non-idempotent POST without explicit idempotencyKey MUST NOT attach Idempotency-Key and MUST NOT retry!
    const nonIdemErr = await p.projects.create({ name: "No Retry" }).catch((e: unknown) => e);
    assert.ok(nonIdemErr instanceof PlatformError && nonIdemErr.status === 503);

    // Guaranteed-idempotent POSTs (/v1/api-keys, /secret-exports, /mail/send non-batch) auto-attach Idempotency-Key and retry!
    const keyRes = await p.apiKeys.create({ name: "ci", scopes: ["project:read"] });
    assert.equal(keyRes.token, "impk_new");
    const expRes = await p.secrets.createExport(PROJ, {
      source_service_id: SVC,
      source_kind: "database_url",
      target_service_id: "svc_sec",
      destination: { path: "app/db", field: "url" },
      mode: "create",
    });
    assert.equal(expRes.id, "exp_retry");
    const mailRes = await p.mail.send(PROJ, "svc_mail", {
      from: "hi@mail.acme.test",
      to: ["u@example.net"],
      subject: "Hi",
      text: "Hello",
    });
    assert.equal(mailRes.id, "msg_retry");

    // /mail/send/batch is NOT guaranteed-idempotent: no auto Idempotency-Key and NO retry!
    const batchErr = await p.mail
      .sendBatch(PROJ, "svc_mail", { messages: [{ from: "hi@mail.acme.test", to: ["u@example.net"], subject: "Hi", text: "Hello" }] })
      .catch((e: unknown) => e);
    assert.ok(batchErr instanceof PlatformError && batchErr.status === 503);

    const [get, post, postFail, key1, key2, exp1, exp2, mail1, mail2, batchCall] = s.calls;
    assert.ok(get && post && postFail && key1 && key2 && exp1 && exp2 && mail1 && mail2 && batchCall);
    assert.equal(get.method, "GET");
    assert.equal(get.url.href, `${BASE}/v1/projects`);
    assert.equal(get.headers.get("authorization"), "Bearer impk_test_secret");
    assert.equal(get.headers.get("user-agent"), `impulse-platform-typescript/${VERSION}`);
    assert.equal(get.headers.get("x-impulse-actor"), "ops@acme.test");
    assert.ok(get.headers.get("x-request-id"));
    assert.equal(get.headers.get("idempotency-key"), null);

    assert.equal(post.method, "POST");
    assert.equal(post.headers.get("idempotency-key"), null);
    assert.equal(postFail.headers.get("idempotency-key"), null);
    assert.notEqual(get.headers.get("x-request-id"), post.headers.get("x-request-id"));
    assert.deepEqual(post.json, { name: "Acme App", slug: "acme-app" });

    assert.ok(key1.headers.get("idempotency-key"));
    assert.equal(key1.headers.get("idempotency-key"), key2.headers.get("idempotency-key"));
    assert.ok(exp1.headers.get("idempotency-key"));
    assert.equal(exp1.headers.get("idempotency-key"), exp2.headers.get("idempotency-key"));
    assert.ok(mail1.headers.get("idempotency-key"));
    assert.equal(mail1.headers.get("idempotency-key"), mail2.headers.get("idempotency-key"));
    assert.equal(batchCall.headers.get("idempotency-key"), null);
    assert.equal(s.left(), 0);
  });

  it("preserves X-Request-Id and Idempotency-Key across 429/502/503/504 and network retries", async () => {
    const s = scripted(
      platformError(429, "rate limit exceeded", "rate_limited", { "Retry-After": "0" }),
      new TypeError("socket hang up"),
      platformError(503, "temporarily unavailable", undefined, { "Retry-After": "0" }),
      json(201, sampleProject),
    );
    const p = platformClient(s.fetch, { maxRetries: 3 });
    const created = await p.projects.create({ name: "Acme App" }, { idempotencyKey: "idem-custom-123" });
    assert.equal(created.id, PROJ);
    assert.equal(s.calls.length, 4);
    assert.deepEqual(new Set(s.calls.map((c) => c.headers.get("idempotency-key"))), new Set(["idem-custom-123"]));
    assert.equal(new Set(s.calls.map((c) => c.headers.get("x-request-id"))).size, 1);
  });

  it("retries cut response bodies and respects Retry-After cap of 60 seconds", async () => {
    const cut = scripted(streamed(['{"id":'], { cut: true, type: "application/json" }), json(200, sampleProject));
    const got = await platformClient(cut.fetch).projects.get(PROJ);
    assert.equal(got.slug, "acme-app");
    assert.equal(cut.calls.length, 2);

    const longWait = scripted(platformError(429, "slow down", "rate_limited", { "Retry-After": "120" }));
    const err = await platformClient(longWait.fetch).projects.get(PROJ).catch((e: unknown) => e);
    assert.ok(err instanceof PlatformError);
    assert.equal(err.status, 429);
    assert.equal(err.code, "rate_limited");
    assert.equal(longWait.calls.length, 1);
  });

  it("decodes Platform {error, code}, plain {error}, RFC 7807 Problem, and non-JSON responses", async () => {
    const s1 = scripted(
      platformError(403, "key is pinned to another environment", "environment_pinned", { "X-Request-Id": "req_env_1" }),
    );
    const e1 = await platformClient(s1.fetch).projects.update(PROJ, { name: "X" }).catch((e: unknown) => e);
    assert.ok(e1 instanceof PlatformError && e1 instanceof ImpulseComputeError);
    assert.equal(e1.status, 403);
    assert.equal(e1.code, "environment_pinned");
    assert.equal(e1.detail, "key is pinned to another environment");
    assert.equal(e1.requestId, "req_env_1");
    assert.equal(e1.retryable, false);

    const s2 = scripted(platformError(404, "project not found"));
    const e2 = await platformClient(s2.fetch).projects.get(PROJ).catch((e: unknown) => e);
    assert.ok(e2 instanceof PlatformError);
    assert.equal(e2.code, "not_found");
    assert.equal(e2.detail, "project not found");

    const s3 = scripted(problem(429, "quota_exceeded", { retryable: false, detail: "limit reached" }));
    const e3 = await platformClient(s3.fetch).projects.create({ name: "X" }).catch((e: unknown) => e);
    assert.ok(e3 instanceof PlatformError);
    assert.equal(e3.code, "quota_exceeded");
    assert.equal(e3.retryable, false);
    assert.equal(s3.calls.length, 1);

    const s4 = scripted(new Response("<html>502 Bad Gateway</html>", { status: 502, headers: { "Content-Type": "text/html" } }));
    const e4 = await platformClient(s4.fetch, { maxRetries: 0 }).projects.list().catch((e: unknown) => e);
    assert.ok(e4 instanceof PlatformError);
    assert.equal(e4.code, "unexpected_response");
    assert.equal(e4.retryable, true);
  });

  it("handles request timeouts and caller AbortSignal", async () => {
    const s1 = scripted(hanging());
    const e1 = await platformClient(s1.fetch, { maxRetries: 0, timeoutMs: 40 }).projects.list().catch((e: unknown) => e);
    assert.ok(e1 instanceof PlatformConnectionError);
    assert.equal(e1.timedOut, true);

    const s2 = scripted(hanging());
    const ctl = new AbortController();
    const pending = platformClient(s2.fetch).projects.list({ signal: ctl.signal });
    ctl.abort(new Error("cancelled by user"));
    await assert.rejects(pending, /cancelled by user/);
  });

  it("reads IMPULSE_PLATFORM_API_KEY and IMPULSE_PLATFORM_API_URL from environment", async () => {
    const savedKey = process.env.IMPULSE_PLATFORM_API_KEY;
    const savedUrl = process.env.IMPULSE_PLATFORM_API_URL;
    try {
      delete process.env.IMPULSE_PLATFORM_API_KEY;
      assert.throws(() => new Platform({ fetch: scripted().fetch }), /IMPULSE_PLATFORM_API_KEY/);
      process.env.IMPULSE_PLATFORM_API_KEY = "impk_from_env";
      process.env.IMPULSE_PLATFORM_API_URL = "https://env.impulse.test///";
      const s = scripted(json(200, { projects: [] }));
      const p = new ImpulsePlatform({ fetch: s.fetch });
      assert.deepEqual(await p.projects.list(), []);
      assert.equal(s.calls[0]?.url.href, "https://env.impulse.test/v1/projects");
      assert.equal(s.calls[0]?.headers.get("authorization"), "Bearer impk_from_env");
    } finally {
      if (savedKey === undefined) delete process.env.IMPULSE_PLATFORM_API_KEY;
      else process.env.IMPULSE_PLATFORM_API_KEY = savedKey;
      if (savedUrl === undefined) delete process.env.IMPULSE_PLATFORM_API_URL;
      else process.env.IMPULSE_PLATFORM_API_URL = savedUrl;
    }
  });
});

describe("Platform projects and environments (Track 3E)", () => {
  it("supports projects CRUD", async () => {
    const s = scripted(
      json(200, { projects: [sampleProject] }),
      json(200, sampleProject),
      json(201, sampleProject),
      json(200, { ...sampleProject, name: "Renamed", slug: "renamed" }),
    );
    const p = platformClient(s.fetch);
    assert.equal((await p.projects.list()).length, 1);
    assert.equal((await p.projects.get(PROJ)).slug, "acme-app");
    assert.equal((await p.projects.create({ name: "Acme App", slug: "acme-app" })).id, PROJ);
    const updated = await p.projects.update(PROJ, { name: "Renamed", slug: "renamed" });
    assert.equal(updated.name, "Renamed");
    assert.equal(s.calls[3]?.method, "PATCH");
    assert.equal(s.calls[3]?.url.pathname, `/v1/projects/${PROJ}`);
  });

  it("supports environments CRUD, dry_run promote, pending_approval promote, approve and reject", async () => {
    const promotion = {
      id: "prom_1",
      org_id: "org_1",
      project_id: PROJ,
      source_environment_id: ENV_ID,
      target_environment_id: "prod_env_id",
      service_name: "web",
      artifact_ref: "dep_123",
      status: "pending_approval",
      requested_by_key: "key_1",
      requested_by_actor: "alice",
      created_at: "2026-12-28T10:00:00Z",
      updated_at: "2026-12-28T10:00:00Z",
    };

    const s = scripted(
      json(200, { environments: [sampleEnv] }),
      json(200, {
        environment: sampleEnv,
        resources: [
          {
            id: "res_1",
            environment_id: ENV_ID,
            project_id: PROJ,
            source_service_id: SVC,
            service_type: "postgres",
            mode: "branch",
            external_ref: "staging",
            status: "ready",
            created_at: "2026-12-28T10:00:00Z",
            updated_at: "2026-12-28T10:00:00Z",
          },
        ],
      }),
      json(201, { environment: { ...sampleEnv, slug: "pr-42", kind: "preview", pr_number: 42 } }),
      json(200, { environment: { ...sampleEnv, require_approval: true } }),
      json(200, {
        dry_run: true,
        source_environment: sampleEnv,
        target_environment: { ...sampleEnv, slug: "production", kind: "production", require_approval: true },
        diff: {
          source_slug: "staging",
          target_slug: "production",
          source_resource_count: 1,
          target_resource_count: 1,
          requires_approval: true,
        },
      }),
      json(202, { promotion }),
      json(200, { promotions: [promotion] }),
      json(200, { promotion: { ...promotion, status: "succeeded", decided_by_key: "key_2", decided_by_actor: "bob" } }),
      json(200, { promotion: { ...promotion, status: "rejected", error_msg: "hold release" } }),
      json(202, { deleted: true, environment: { ...sampleEnv, status: "deleting" } }),
    );

    const p = platformClient(s.fetch);
    const envs = await p.environments.list(PROJ);
    assert.equal(envs[0]?.slug, "staging");

    const detail = await p.environments.get(PROJ, "staging");
    assert.equal(detail.environment.id, ENV_ID);
    assert.equal(detail.resources[0]?.mode, "branch");

    const preview = await p.environments.create(PROJ, {
      slug: "pr-42",
      kind: "preview",
      isolation: "lightweight",
      branch_database: true,
      ttl_hours: 72,
      git_branch: "feat/demo",
      pr_number: 42,
    });
    assert.equal(preview.pr_number, 42);
    assert.deepEqual(s.calls[2]?.json, {
      slug: "pr-42",
      kind: "preview",
      isolation: "lightweight",
      branch_database: true,
      ttl_hours: 72,
      git_branch: "feat/demo",
      pr_number: 42,
    });

    const updated = await p.environments.update(PROJ, "staging", { require_approval: true });
    assert.equal(updated.require_approval, true);

    const dry = await p.environments.promote(PROJ, "production", {
      source_environment: "staging",
      service: "web",
      dry_run: true,
    });
    assert.equal(dry.dry_run, true);
    assert.equal(dry.diff?.requires_approval, true);
    assert.equal(s.calls[4]?.url.pathname, `/v1/projects/${PROJ}/environments/production/promote`);

    const pending = await p.environments.promote(PROJ, "production", {
      source_environment: "staging",
      service: "web",
      deployment_id: "dep_123",
      message: "Release v1.2",
    });
    assert.equal(pending.promotion?.status, "pending_approval");

    const proms = await p.environments.listPromotions(PROJ, "production");
    assert.equal(proms.length, 1);

    const approved = await p.environments.approvePromotion(PROJ, "production", "prom_1", { message: "LGTM" });
    assert.equal(approved.status, "succeeded");
    assert.equal(s.calls[7]?.url.pathname, `/v1/projects/${PROJ}/environments/production/promotions/prom_1/approve`);

    const rejected = await p.environments.rejectPromotion(PROJ, "production", "prom_1", { reason: "hold release" });
    assert.equal(rejected.status, "rejected");
    assert.equal(s.calls[8]?.url.pathname, `/v1/projects/${PROJ}/environments/production/promotions/prom_1/reject`);

    const del = await p.environments.delete(PROJ, "pr-42");
    assert.equal(del.deleted, true);
    assert.equal(del.environment.status, "deleting");
    assert.equal(s.left(), 0);
  });
});

describe("Platform services and waitReady", () => {
  it("supports lifecycle operations, ?live=1, credential reveal, and generic action", async () => {
    const s = scripted(
      json(200, { services: [sampleService] }),
      json(200, { ...sampleService, live: { health: "healthy" } }),
      json(202, { ...sampleService, status: "provisioning" }),
      json(202, { ...sampleService, status: "ready" }),
      json(202, { ...sampleService, status: "suspending" }),
      json(202, { ...sampleService, status: "unsuspending" }),
      json(200, { key: "DATABASE_URL", value: "postgres://user:pass@host/db" }),
      json(200, { action: "list_extensions", status: "ok", result: { extensions: ["pgvector"] } }),
      json(202, { ...sampleService, status: "deleting" }),
    );
    const p = platformClient(s.fetch);
    assert.equal((await p.services.list(PROJ)).length, 1);
    const liveSvc = await p.services.get(PROJ, SVC, { live: true });
    assert.equal(liveSvc.live?.health, "healthy");
    assert.equal(s.calls[1]?.url.search, "?live=1");

    assert.equal((await p.services.create(PROJ, { type: "postgres", plan: "starter", name: "main-db" })).status, "provisioning");
    await p.services.rotate(PROJ, SVC);
    await p.services.suspend(PROJ, SVC);
    await p.services.unsuspend(PROJ, SVC);
    const cred = await p.services.credential(PROJ, SVC);
    assert.equal(cred.key, "DATABASE_URL");
    const act = await p.services.action(PROJ, SVC, "list_extensions");
    assert.deepEqual(act.result, { extensions: ["pgvector"] });
    assert.equal((await p.services.delete(PROJ, SVC)).status, "deleting");
    assert.equal(s.left(), 0);
  });

  it("waitReady polls until ready and fails cleanly on error, deleted, or timeout", async () => {
    const okScript = scripted(
      json(200, { ...sampleService, status: "provisioning" }),
      json(200, { ...sampleService, status: "provisioning" }),
      json(200, { ...sampleService, status: "ready" }),
    );
    const ready = await platformClient(okScript.fetch).services.waitReady(PROJ, SVC, { pollIntervalMs: 1, timeoutMs: 2000 });
    assert.equal(ready.status, "ready");
    assert.equal(okScript.calls.length, 3);

    const errScript = scripted(json(200, { ...sampleService, status: "error", error: "quota reached" }));
    const err = await platformClient(errScript.fetch)
      .services.waitReady(PROJ, SVC, { pollIntervalMs: 1 })
      .catch((e: unknown) => e);
    assert.ok(err instanceof PlatformError);
    assert.equal(err.code, "service_error");
    assert.match(err.message, /quota reached/);

    const timeoutScript = scripted(
      json(200, { ...sampleService, status: "provisioning" }),
      json(200, { ...sampleService, status: "provisioning" }),
      json(200, { ...sampleService, status: "provisioning" }),
    );
    const timeoutErr = await platformClient(timeoutScript.fetch)
      .services.waitReady(PROJ, SVC, { pollIntervalMs: 5, timeoutMs: 1 })
      .catch((e: unknown) => e);
    assert.ok(timeoutErr instanceof PlatformError);
    assert.equal(timeoutErr.code, "service_wait_timeout");
  });
});

describe("Platform 8-service helpers", () => {
  it("covers postgres helpers", async () => {
    const ok = (action: string, result: Record<string, unknown> = {}) => json(200, { action, status: "ok", result });
    const s = scripted(
      ok("service_health", { health: "healthy" }),
      ok("list_backups", { backups: [] }),
      ok("backup_now", { queued: true }),
      ok("list_branches", { branches: [{ branch: "main" }] }),
      ok("create_branch", { branch: "feat-1" }),
      ok("delete_branch", { deleted: true }),
      ok("list_ip_allowlist", { entries: [] }),
      ok("add_ip", { ip_address: "203.0.113.10" }),
      ok("remove_ip", { removed: true }),
      ok("kill_connections", { killed: 2 }),
    );
    const pg = platformClient(s.fetch).postgres;
    await pg.health(PROJ, SVC);
    await pg.listBackups(PROJ, SVC);
    await pg.backupNow(PROJ, SVC, { label: "pre-deploy" });
    await pg.listBranches(PROJ, SVC);
    await pg.createBranch(PROJ, SVC, { name: "feat-1", parent_db: "main", ttl_hours: 48 });
    await pg.deleteBranch(PROJ, SVC, "feat-1");
    await pg.listAllowlist(PROJ, SVC);
    await pg.addIp(PROJ, SVC, { ip_address: "203.0.113.10", ip_label: "office" });
    await pg.removeIp(PROJ, SVC, "203.0.113.10");
    await pg.action(PROJ, SVC, "kill_connections");

    assert.deepEqual(
      s.calls.map((c) => c.url.pathname.split("/").pop()),
      [
        "service_health",
        "list_backups",
        "backup_now",
        "list_branches",
        "create_branch",
        "delete_branch",
        "list_ip_allowlist",
        "add_ip",
        "remove_ip",
        "kill_connections",
      ],
    );
    assert.deepEqual(s.calls[4]?.json, { name: "feat-1", parent_db: "main", ttl_hours: 48 });
    assert.deepEqual(s.calls[5]?.json, { name: "feat-1" });
    assert.deepEqual(s.calls[7]?.json, { ip_address: "203.0.113.10", ip_label: "office" });
    assert.deepEqual(s.calls[8]?.json, { ip_address: "203.0.113.10" });
  });

  it("covers objects actions and dedicated STS rule routes", async () => {
    const ok = (action: string, result: Record<string, unknown> = {}) => json(200, { action, status: "ok", result });
    const rule = {
      id: "rule_1",
      org_id: "org_1",
      project_id: PROJ,
      objects_service_id: SVC,
      environment_id: ENV_ID,
      name: "avatars",
      bucket: "uploads",
      prefix_template: "env/${env}/${sub}/",
      access: "read_write",
      allowed_roles: ["authenticated"],
      max_ttl_seconds: 900,
      enabled: true,
      created_at: "2026-12-28T10:00:00Z",
      updated_at: "2026-12-28T10:00:00Z",
    };
    const s = scripted(
      ok("service_health"),
      ok("list_buckets", { buckets: [{ name: "uploads" }] }),
      ok("create_bucket"),
      ok("delete_bucket"),
      ok("list_objects", { objects: [] }),
      ok("prepare_object_upload", { url: "https://s3.test/put" }),
      ok("prepare_object_download", { url: "https://s3.test/get" }),
      json(200, { rules: [rule] }),
      json(201, { rule }),
      empty(204),
      ok("usage_history"),
    );
    const obj = platformClient(s.fetch).objects;
    await obj.health(PROJ, SVC);
    await obj.listBuckets(PROJ, SVC);
    await obj.createBucket(PROJ, SVC, "uploads");
    await obj.deleteBucket(PROJ, SVC, "old-bucket");
    await obj.listObjects(PROJ, SVC, { bucket: "uploads", prefix: "avatars/", limit: 25, continuation_token: "tok_1" });
    await obj.prepareUpload(PROJ, SVC, { bucket: "uploads", object_key: "avatars/a.png", expires_in: 300 });
    await obj.prepareDownload(PROJ, SVC, { bucket: "uploads", object_key: "avatars/a.png", expires_in: 120 });
    const rules = await obj.listStsRules(PROJ, SVC);
    assert.equal(rules[0]?.id, "rule_1");
    const createdRule = await obj.createStsRule(PROJ, SVC, {
      name: "avatars",
      bucket: "uploads",
      prefix_template: "env/${env}/${sub}/",
      access: "read_write",
      environment_id: ENV_ID,
      allowed_roles: ["authenticated"],
      max_ttl_seconds: 900,
    });
    assert.equal(createdRule.environment_id, ENV_ID);
    await obj.deleteStsRule(PROJ, SVC, "rule_1");
    await obj.action(PROJ, SVC, "usage_history");

    assert.deepEqual(s.calls[2]?.json, { name: "uploads" });
    assert.deepEqual(s.calls[3]?.json, { bucket: "old-bucket" });
    assert.deepEqual(s.calls[4]?.json, { bucket: "uploads", prefix: "avatars/", limit: 25, continuation_token: "tok_1" });
    assert.deepEqual(s.calls[5]?.json, { bucket: "uploads", object_key: "avatars/a.png", expires_in: 300 });
    assert.deepEqual(s.calls[6]?.json, { bucket: "uploads", object_key: "avatars/a.png", expires_in: 120 });
    assert.equal(s.calls[7]?.url.pathname, `/v1/projects/${PROJ}/services/${SVC}/sts-rules`);
    assert.equal(s.calls[8]?.method, "POST");
    assert.equal(s.calls[9]?.url.pathname, `/v1/projects/${PROJ}/services/${SVC}/sts-rules/rule_1`);
    assert.equal(s.calls[9]?.method, "DELETE");
  });

  it("covers auth, cache, and search helpers", async () => {
    const ok = (action: string, result: Record<string, unknown> = {}) => json(200, { action, status: "ok", result });
    const s = scripted(
      ok("service_health"),
      ok("get_usage"),
      ok("list_users", { users: [] }),
      ok("create_user", { id: "usr_1" }),
      ok("ban_user"),
      ok("unban_user"),
      ok("list_sessions", { sessions: [] }),
      ok("get_role_config"),
      // cache
      ok("service_health"),
      ok("get_config", { plan_type: "shared", tls_enabled: true, maxmemory_mb: 256, max_clients: 100, eviction_policy: "allkeys-lru" }),
      ok("get_metrics", { used_memory_bytes: 1024, maxmemory_bytes: 268435456, key_count: 5, connected_clients: 1, evicted_keys: 0, expired_keys: 0, keyspace_hits: 9, keyspace_misses: 1, hit_rate: 0.9, uptime_seconds: 100, persistence_status: "ok" }),
      ok("flush_cache", { flushed: true }),
      ok("list_snapshots", { snapshots: [], count: 0 }),
      ok("create_snapshot", { id: "1", type: "manual", status: "ready", storage: "managed", size_bytes: 512, checksum_sha256: null, restorable: true, expires_at: null, created_at: null }),
      ok("restore_snapshot", { id: "1", type: "manual", status: "restoring", storage: "managed", size_bytes: 512, checksum_sha256: null, restorable: true, expires_at: null, created_at: null }),
      ok("list_ip_allowlist"),
      // search
      ok("service_health"),
      ok("list_indexes", { indexes: [{ name: "products" }] }),
      ok("create_index"),
      ok("delete_index"),
      ok("query", { hits: [] }),
      ok("list_tasks"),
    );
    const p = platformClient(s.fetch);

    await p.auth.health(PROJ, SVC);
    await p.auth.getUsage(PROJ, SVC);
    await p.auth.listUsers(PROJ, SVC, { page: 1, per_page: 20, search: "alice" });
    await p.auth.createUser(PROJ, SVC, { email: "alice@acme.test", full_name: "Alice" });
    await p.auth.banUser(PROJ, SVC, { user_id: "usr_1" });
    await p.auth.unbanUser(PROJ, SVC, "usr_1");
    await p.auth.listSessions(PROJ, SVC, { user_id: "usr_1" });
    await p.auth.action(PROJ, SVC, "get_role_config");

    await p.cache.health(PROJ, SVC);
    const cfg = await p.cache.getConfig(PROJ, SVC);
    assert.equal(cfg.result?.tls_enabled, true);
    const metrics = await p.cache.getMetrics(PROJ, SVC);
    assert.equal(metrics.result?.hit_rate, 0.9);
    const flushed = await p.cache.flush(PROJ, SVC);
    assert.equal(flushed.result?.flushed, true);
    await p.cache.listSnapshots(PROJ, SVC);
    await p.cache.createSnapshot(PROJ, SVC);
    await p.cache.restoreSnapshot(PROJ, SVC, "1");
    await p.cache.action(PROJ, SVC, "list_ip_allowlist");

    await p.search.health(PROJ, SVC);
    await p.search.listIndexes(PROJ, SVC);
    await p.search.createIndex(PROJ, SVC, { name: "products" });
    await p.search.deleteIndex(PROJ, SVC, "products");
    await p.search.query(PROJ, SVC, { index: "products", query: "laptop", limit: 10, offset: 5 });
    await p.search.action(PROJ, SVC, "list_tasks");

    assert.deepEqual(s.calls[4]?.json, { user_id: "usr_1" });
    assert.deepEqual(s.calls[11]?.json, { confirm: true });
    assert.deepEqual(s.calls[14]?.json, { snapshot_id: "1", confirm: true });
    assert.deepEqual(s.calls[18]?.json, { name: "products" });
    assert.deepEqual(s.calls[19]?.json, { name: "products" });
    assert.deepEqual(s.calls[20]?.json, { index: "products", query: "laptop", limit: 10, offset: 5 });
    assert.equal(s.left(), 0);
  });

  it("covers secrets actions, secret sinks, and secret export lifecycle", async () => {
    const ok = (action: string, result: Record<string, unknown> = {}) => json(200, { action, status: "ok", result });
    const exp = {
      id: "exp_1",
      org_id: "org_1",
      project_id: PROJ,
      source_service_id: SVC,
      source_kind: "database_url",
      source_generation: 1,
      target_service_id: "svc_sec",
      destination_namespace: "ns_1",
      destination_path: "staging/app",
      destination_field: "DATABASE_URL",
      mode: "create",
      state: "pending",
      attempt_count: 0,
      created_at: "2026-12-28T10:00:00Z",
      updated_at: "2026-12-28T10:00:00Z",
    };
    const s = scripted(
      ok("service_health"),
      ok("list_namespaces", { namespaces: [{ name: "default", label: "Default" }], count: 1 }),
      ok("list_secrets", { namespace: "default", path: "/app", secrets: [], count: 0, truncated: false }),
      ok("put_secret", { namespace: "default", path: "/app", key: "API_KEY", version: 1 }),
      ok("reveal_secret", { namespace: "default", path: "/app", key: "API_KEY", value: "s3cr3t", comment: "", version: 1 }),
      ok("delete_secret", { namespace: "default", path: "/app", key: "API_KEY", deleted: true }),
      json(200, { sinks: [{ target_service_id: "svc_sec", name: "Vault", status: "ready", eligible: true }] }),
      json(200, { exports: [exp] }),
      json(202, { export: exp }),
      json(200, { export: { ...exp, state: "failed", error_code: "secret_sink_unavailable" } }),
      json(202, { export: { ...exp, state: "pending", attempt_count: 1 } }),
      ok("get_usage"),
    );
    const sec = platformClient(s.fetch).secrets;

    await sec.health(PROJ, "svc_sec");
    await sec.listNamespaces(PROJ, "svc_sec");
    await sec.listSecrets(PROJ, "svc_sec", { namespace: "default", path: "/app" });
    await sec.putSecret(PROJ, "svc_sec", { namespace: "default", path: "/app", key: "API_KEY", value: "s3cr3t" });
    const revealed = await sec.revealSecret(PROJ, "svc_sec", { namespace: "default", path: "/app", key: "API_KEY" });
    assert.equal(revealed.result?.value, "s3cr3t");
    await sec.deleteSecret(PROJ, "svc_sec", { namespace: "default", path: "/app", key: "API_KEY" });

    const sinks = await sec.listSinks(PROJ);
    assert.equal(sinks[0]?.eligible, true);
    const exportsList = await sec.listExports(PROJ);
    assert.equal(exportsList.length, 1);
    const createdExp = await sec.createExport(PROJ, {
      source_service_id: SVC,
      source_kind: "database_url",
      target_service_id: "svc_sec",
      destination: { path: "staging/app", field: "DATABASE_URL" },
      mode: "create",
    });
    assert.equal(createdExp.id, "exp_1");
    assert.ok(s.calls[8]?.headers.get("idempotency-key"));
    const fetchedExp = await sec.getExport(PROJ, "exp_1");
    assert.equal(fetchedExp.state, "failed");
    const retried = await sec.retryExport(PROJ, "exp_1");
    assert.equal(retried.attempt_count, 1);
    assert.equal(s.calls[10]?.url.pathname, `/v1/projects/${PROJ}/secret-exports/exp_1/retry`);
    await sec.action(PROJ, "svc_sec", "get_usage");
    assert.equal(s.left(), 0);
  });

  it("covers realtime and mail helpers including /mail/send and /mail/send/batch", async () => {
    const ok = (action: string, result: Record<string, unknown> = {}) => json(200, { action, status: "ok", result });
    const s = scripted(
      ok("service_health"),
      ok("get_usage"),
      ok("list_namespaces", { namespaces: [], count: 0 }),
      ok("create_namespace"),
      ok("delete_namespace", { name: "chat", deleted: true }),
      ok("list_channels", { channels: [{ name: "chat:room1", num_clients: 3 }], count: 1 }),
      ok("get_presence", { channel: "chat:room1", clients: [], count: 0 }),
      ok("publish_message", { channel: "chat:room1", published: true, offset: 1, epoch: "e1" }),
      ok("mint_test_token", { token: "jwt_1", subject: "user_1", channel: "chat:room1", expires_at: null }),
      ok("get_auth_config"),
      // mail
      ok("get_usage", { quota_used: 12, quota_month: 10000, domains_verified: 1, sending_paused: false }),
      ok("list_domains", { domains: [{ domain: "mail.acme.test", verified: true }] }),
      ok("add_domain", { domain: "alerts.acme.test", dkim_selector: "s1", dkim_public_key: "pk" }),
      ok("remove_domain"),
      json(202, { id: "msg_1", status: "queued" }),
      json(202, { ids: ["msg_2", "msg_3"], status: "queued" }),
      ok("list_suppressions"),
    );
    const p = platformClient(s.fetch);

    await p.realtime.health(PROJ, "svc_rt");
    await p.realtime.getUsage(PROJ, "svc_rt");
    await p.realtime.listNamespaces(PROJ, "svc_rt");
    await p.realtime.createNamespace(PROJ, "svc_rt", { name: "chat", presence: true, history_size: 50 });
    await p.realtime.deleteNamespace(PROJ, "svc_rt", "chat");
    const chans = await p.realtime.listChannels(PROJ, "svc_rt", { pattern: "chat:*" });
    assert.equal(chans.result?.channels[0]?.num_clients, 3);
    await p.realtime.getPresence(PROJ, "svc_rt", "chat:room1");
    const pub = await p.realtime.publish(PROJ, "svc_rt", { channel: "chat:room1", data: { text: "hi" } });
    assert.equal(pub.result?.published, true);
    const tok = await p.realtime.mintTestToken(PROJ, "svc_rt", { subject: "user_1", channel: "chat:room1", ttl_seconds: 300 });
    assert.equal(tok.result?.token, "jwt_1");
    await p.realtime.action(PROJ, "svc_rt", "get_auth_config");

    const usage = await p.mail.getUsage(PROJ, "svc_mail");
    assert.equal(usage.result?.quota_used, 12);
    await p.mail.listDomains(PROJ, "svc_mail");
    await p.mail.addDomain(PROJ, "svc_mail", "alerts.acme.test");
    await p.mail.removeDomain(PROJ, "svc_mail", "alerts.acme.test");
    const sent = await p.mail.send(PROJ, "svc_mail", {
      from: "hi@mail.acme.test",
      to: ["user@example.net"],
      subject: "Hello",
      text: "Welcome",
    });
    assert.equal(sent.id, "msg_1");
    assert.equal(s.calls[14]?.url.pathname, `/v1/projects/${PROJ}/services/svc_mail/mail/send`);
    assert.ok(s.calls[14]?.headers.get("idempotency-key"));

    const batch = await p.mail.sendBatch(PROJ, "svc_mail", {
      messages: [
        { from: "hi@mail.acme.test", to: ["a@example.net"], subject: "A", text: "1" },
        { from: "hi@mail.acme.test", to: ["b@example.net"], subject: "B", text: "2" },
      ],
    });
    assert.deepEqual(batch.ids, ["msg_2", "msg_3"]);
    assert.equal(s.calls[15]?.url.pathname, `/v1/projects/${PROJ}/services/svc_mail/mail/send/batch`);
    await p.mail.action(PROJ, "svc_mail", "list_suppressions");
    assert.equal(s.left(), 0);
  });

  it("covers messaging, cdcStreams, and Postgres CDC helpers (Track 4)", async () => {
    const ok = (action: string, result: Record<string, unknown> = {}) => json(200, { action, status: "ok", result });
    const sampleTopic = {
      topic_id: "top_1",
      name: "orders.events",
      description: "Order lifecycle events",
      retention_max_age_seconds: 86400,
      retention_max_bytes: 1048576,
      created_at: "2026-12-28T10:00:00Z",
      updated_at: "2026-12-28T10:00:00Z",
    };
    const sampleSub = {
      subscription_id: "sub_1",
      topic_id: "top_1",
      name: "orders-hook",
      endpoint_url: "https://hooks.acme.test/orders",
      status: "active",
      created_at: "2026-12-28T10:00:00Z",
    };
    const sampleDelivery = {
      delivery_id: "del_1",
      topic_id: "top_1",
      subscription_id: "sub_1",
      message_id: "msg_1",
      state: "dead_lettered",
      attempt_count: 5,
      last_status_code: 500,
      created_at: "2026-12-28T10:00:00Z",
      updated_at: "2026-12-28T10:05:00Z",
    };
    const sampleKey = {
      key_id: "key_1",
      label: "ci-publisher",
      prefix: "imsg_abc",
      permissions: ["publish", "topics:read"],
      status: "active",
      created_at: "2026-12-28T10:00:00Z",
      revoked_at: null,
    };
    const sampleCdcStream = {
      id: "cdc_1",
      org_id: "org_1",
      project_id: PROJ,
      source_service_id: SVC,
      target_service_id: "svc_rt",
      sink_kind: "realtime",
      publication_name: "impulse_cdc_orders_rt",
      slot_name: "orders_rt",
      tables: ["public.orders"],
      config: { channel_scope: "owner_column", owner_column: "user_id", allowed_columns: ["id", "status"] },
      status: "pending",
      created_at: "2026-12-28T10:00:00Z",
      updated_at: "2026-12-28T10:00:00Z",
    };

    const s = scripted(
      // messaging (17)
      ok("service_health", { health: "healthy", service_status: "active", plane_reachable: true, endpoint: "https://msg.impulse.test", plan: "pro", region: "dfw" }),
      ok("get_usage", { range: "7d", plan: "pro", region: "dfw", usage: { retained_storage_mb: 12.5, retained_limit_mb: 1024 }, limits: { max_topics: 50, max_subscriptions: 100, max_https_keys: 20, max_native_connections: 50, max_publish_mps: 1000, max_retained_bytes: 1073741824 } }),
      ok("list_topics", { topics: [sampleTopic], next_cursor: "cur_2" }),
      ok("create_topic", { topic: sampleTopic }),
      ok("update_topic", { topic: { ...sampleTopic, description: "Updated" } }),
      ok("delete_topic", { topic_id: "top_1", deleted: true, operation_id: "op_1" }),
      ok("list_subscriptions", { topic_id: "top_1", subscriptions: [sampleSub], next_cursor: null }),
      ok("create_subscription", { subscription: sampleSub, signing_secret: "whsec_123" }),
      ok("delete_subscription", { subscription_id: "sub_1", deleted: true }),
      ok("publish_message", { topic_id: "top_1", message_id: "msg_1", published_at: "2026-12-28T10:00:00Z" }),
      ok("list_deliveries", { deliveries: [sampleDelivery], next_cursor: null }),
      ok("list_dead_letters", { dead_letters: [sampleDelivery], next_cursor: null }),
      ok("redrive_dead_letters", { subscription_id: "sub_1", redrive_id: "red_1", status: "accepted", queued_count: 1 }),
      ok("list_https_keys", { keys: [sampleKey] }),
      ok("create_https_key", { key: sampleKey, key_secret: "imsg_secret_once" }),
      ok("revoke_https_key", { key_id: "key_1", revoked: true }),
      ok("list_native_credentials", { credentials: [] }),
      // cdcStreams (3)
      json(200, { streams: [sampleCdcStream] }),
      json(201, sampleCdcStream),
      empty(204),
      // postgres CDC (4)
      ok("cdc_status", { wal_level: "logical", wal_logical: true, max_slot_wal_keep_size: "2048MB", max_replication_slots: 10, max_wal_senders: 10, slots: [], publications: { search: "impulse_search_pub", realtime: "impulse_realtime_pub" } }),
      ok("cdc_logical_enable", { wal_level: "logical", max_slot_wal_keep_size: "4096MB", max_replication_slots: 12, max_wal_senders: 12, restarted: true }),
      ok("cdc_configure_publication", { configured: true, kind: "realtime", publication: "impulse_realtime_pub", slot_name: "impulse_realtime_cdc_1", tables: ["public.orders"], table_count: 1, replica_identity_full: true, wal_level: "logical", wal_logical: true, wal_notice: null }),
      ok("cdc_drop_slot", { slot_name: "impulse_realtime_cdc_1", dropped: true, already_absent: false, terminated_pid: null }),
    );
    const p = platformClient(s.fetch);

    const h = await p.messaging.health(PROJ, "svc_msg");
    assert.equal(h.result?.health, "healthy");
    const usage = await p.messaging.getUsage(PROJ, "svc_msg", { range: "7d" });
    assert.equal(usage.result?.range, "7d");
    const topics = await p.messaging.listTopics(PROJ, "svc_msg", { limit: 25, cursor: "cur_1" });
    assert.equal(topics.result?.topics[0]?.topic_id, "top_1");
    await p.messaging.createTopic(PROJ, "svc_msg", {
      name: "orders.events",
      description: "Order lifecycle events",
      retention_max_age_seconds: 86400,
      retention_max_bytes: 1048576,
    });
    await p.messaging.updateTopic(PROJ, "svc_msg", { topic_id: "top_1", description: "Updated" });
    await p.messaging.deleteTopic(PROJ, "svc_msg", "top_1");
    const subs = await p.messaging.listSubscriptions(PROJ, "svc_msg", { topic_id: "top_1", limit: 10 });
    assert.equal(subs.result?.subscriptions[0]?.subscription_id, "sub_1");
    const createdSub = await p.messaging.createSubscription(PROJ, "svc_msg", {
      topic_id: "top_1",
      name: "orders-hook",
      endpoint_url: "https://hooks.acme.test/orders",
      metadata_filter: { env: "prod" },
      max_attempts: 5,
      timeout_seconds: 15,
      idempotency_key: "idem-sub-1",
    });
    assert.equal(createdSub.result?.signing_secret, "whsec_123");
    await p.messaging.deleteSubscription(PROJ, "svc_msg", "sub_1");
    const pub = await p.messaging.publish(PROJ, "svc_msg", {
      topic_id: "top_1",
      payload: { order_id: 42 },
      content_type: "application/json",
      metadata: { env: "prod" },
      idempotency_key: "idem-pub-1",
    });
    assert.equal(pub.result?.message_id, "msg_1");
    await p.messaging.listDeliveries(PROJ, "svc_msg", { topic_id: "top_1", subscription_id: "sub_1", state: "dead_lettered", limit: 50 });
    const dlq = await p.messaging.listDeadLetters(PROJ, "svc_msg", { topic_id: "top_1", subscription_id: "sub_1", limit: 20 });
    assert.equal(dlq.result?.dead_letters[0]?.delivery_id, "del_1");
    const redrive = await p.messaging.redriveDeadLetters(PROJ, "svc_msg", {
      subscription_id: "sub_1",
      delivery_ids: ["del_1"],
      limit: 100,
      idempotency_key: "idem-redrive-1",
    });
    assert.equal(redrive.result?.queued_count, 1);
    const keys = await p.messaging.listHttpsKeys(PROJ, "svc_msg", { include_revoked: true });
    assert.equal(keys.result?.keys[0]?.key_id, "key_1");
    const newKey = await p.messaging.createHttpsKey(PROJ, "svc_msg", {
      label: "ci-publisher",
      permissions: ["messaging:publish", "messaging:read", "messaging:manage", "publish", "topics:read"],
      idempotency_key: "idem-key-1",
    });
    assert.equal(newKey.result?.key_secret, "imsg_secret_once");
    await p.messaging.revokeHttpsKey(PROJ, "svc_msg", { key_id: "key_1", idempotency_key: "idem-rev-1" });
    await p.messaging.action(PROJ, "svc_msg", "list_native_credentials", { include_terminal: true });

    const streams = await p.cdcStreams.list(PROJ);
    assert.equal(streams[0]?.slot_name, "orders_rt");
    const createdStream = await p.cdcStreams.create(PROJ, {
      source_service_id: SVC,
      target_service_id: "svc_rt",
      sink_kind: "realtime",
      slot_name: "orders_rt",
      tables: ["public.orders"],
      config: { channel_scope: "owner_column", owner_column: "user_id", allowed_columns: ["id", "status"] },
    });
    assert.equal(createdStream.id, "cdc_1");
    await p.cdcStreams.delete(PROJ, "cdc_1");

    const cdcSt = await p.postgres.cdcStatus(PROJ, SVC);
    assert.equal(cdcSt.result?.wal_logical, true);
    const cdcEn = await p.postgres.cdcLogicalEnable(PROJ, SVC, {
      consent_restart: true,
      max_slot_wal_keep_size_mb: 4096,
      max_replication_slots: 12,
      max_wal_senders: 12,
    });
    assert.equal(cdcEn.result?.restarted, true);
    const cdcPub = await p.postgres.cdcConfigurePublication(PROJ, SVC, {
      kind: "realtime",
      tables: ["public.orders"],
      replica_identity_full: true,
    });
    assert.equal(cdcPub.result?.publication, "impulse_realtime_pub");
    const cdcDrop = await p.postgres.cdcDropSlot(PROJ, SVC, "impulse_realtime_cdc_1");
    assert.equal(cdcDrop.result?.dropped, true);

    assert.equal(s.calls[3]?.url.pathname, `/v1/projects/${PROJ}/services/svc_msg/actions/create_topic`);
    assert.deepEqual(s.calls[5]?.json, { topic_id: "top_1" });
    assert.deepEqual(s.calls[8]?.json, { subscription_id: "sub_1" });
    assert.equal(s.calls[17]?.url.pathname, `/v1/projects/${PROJ}/cdc-streams`);
    assert.equal(s.calls[18]?.method, "POST");
    assert.equal(s.calls[19]?.url.pathname, `/v1/projects/${PROJ}/cdc-streams/cdc_1`);
    assert.equal(s.calls[19]?.method, "DELETE");
    assert.equal(s.calls[20]?.url.pathname, `/v1/projects/${PROJ}/services/${SVC}/actions/cdc_status`);
    assert.deepEqual(s.calls[21]?.json, {
      consent_restart: true,
      max_slot_wal_keep_size_mb: 4096,
      max_replication_slots: 12,
      max_wal_senders: 12,
    });
    assert.deepEqual(s.calls[22]?.json, {
      kind: "realtime",
      tables: ["public.orders"],
      replica_identity_full: true,
    });
    assert.deepEqual(s.calls[23]?.json, { slot_name: "impulse_realtime_cdc_1" });
    assert.equal(s.left(), 0);
  });
});

describe("Platform DNS, API Keys (with environment_id pinning), CloudShell and unified Impulse facade", () => {
  it("covers DNS zones and records", async () => {
    const zone = {
      id: "zone_1",
      org_id: "org_1",
      name: "acme.test",
      authority: "platform_route53",
      ns_status: "verified",
      vanity_nameservers: ["ns1.impulse-dns.com"],
      created_at: "2026-12-28T10:00:00Z",
      updated_at: "2026-12-28T10:00:00Z",
    };
    const record = {
      id: "rec_1",
      type: "A",
      host: "app",
      value: "203.0.113.5",
      ttl: 300,
      locked: false,
    };
    const s = scripted(
      json(200, { zones: [zone], count: 1 }),
      json(200, zone),
      json(201, zone),
      json(200, { records: [record], count: 1 }),
      json(200, record),
      json(200, { deleted: true, record_id: "rec_1" }),
      json(200, { deleted: true, zone_id: "zone_1" }),
    );
    const dns = platformClient(s.fetch).dns;
    assert.equal((await dns.listZones({ orgId: "org_1" }))[0]?.name, "acme.test");
    assert.equal(s.calls[0]?.url.search, "?org_id=org_1");
    assert.equal((await dns.getZone("zone_1")).id, "zone_1");
    assert.equal((await dns.createZone({ name: "acme.test" })).id, "zone_1");
    assert.equal((await dns.listRecords("zone_1"))[0]?.host, "app");
    assert.equal((await dns.upsertRecord("zone_1", { type: "A", host: "app", value: "203.0.113.5", ttl: 300 })).id, "rec_1");
    assert.equal((await dns.deleteRecord("zone_1", "rec_1", { force: true })).deleted, true);
    assert.equal(s.calls[5]?.url.search, "?force=true");
    assert.equal((await dns.deleteZone("zone_1", { orgId: "org_1", force: true })).deleted, true);
    assert.equal(s.calls[6]?.url.searchParams.get("org_id"), "org_1");
    assert.equal(s.calls[6]?.url.searchParams.get("force"), "true");
  });

  it("covers API Keys including environment_id pinning and null keys list", async () => {
    const pinnedKey = {
      key_id: "key_env_1",
      org_id: "org_1",
      project_id: PROJ,
      audience: "platform",
      environment_id: ENV_ID,
      scopes: ["project:read", "environment:read", "environment:promote"],
      name: "staging-ci",
      created_at: "2026-12-28T10:00:00Z",
    };
    const s = scripted(
      json(200, { keys: null }),
      json(201, { token: "impk_pinned_token", key: pinnedKey }),
      json(200, { keys: [pinnedKey] }),
      json(200, { key: { ...pinnedKey, scopes: ["project:read", "environment:read"] } }),
      empty(204),
    );
    const keys = platformClient(s.fetch).apiKeys;

    assert.deepEqual(await keys.list(), []);

    const created = await keys.create({
      name: "staging-ci",
      project_id: PROJ,
      environment_id: ENV_ID,
      scopes: ["project:read", "environment:read", "environment:promote"],
    });
    assert.equal(created.token, "impk_pinned_token");
    assert.equal(created.key.environment_id, ENV_ID);
    assert.deepEqual(s.calls[1]?.json, {
      name: "staging-ci",
      project_id: PROJ,
      environment_id: ENV_ID,
      scopes: ["project:read", "environment:read", "environment:promote"],
    });

    const filtered = await keys.list({ projectId: PROJ, environmentId: ENV_ID });
    assert.equal(filtered.length, 1);
    assert.equal(s.calls[2]?.url.searchParams.get("project_id"), PROJ);
    assert.equal(s.calls[2]?.url.searchParams.get("environment_id"), ENV_ID);

    const updated = await keys.update("key_env_1", { scopes: ["project:read", "environment:read"], reason: "least privilege" });
    assert.deepEqual(updated.scopes, ["project:read", "environment:read"]);
    assert.equal(s.calls[3]?.method, "PATCH");

    await keys.revoke("key_env_1", { reason: "rotated" });
    assert.equal(s.calls[4]?.method, "DELETE");
    assert.equal(s.calls[4]?.url.searchParams.get("reason"), "rotated");
  });

  it("covers CloudShell sessions (Track 3D)", async () => {
    const s = scripted(
      json(201, {
        session_id: "cs_1234",
        sandbox_id: "sbx_1234",
        exec_id: "exe_1234",
        ws_url: "wss://api.impulse.test/v1/cloudshell/ws",
        ticket: "ics_single_use_ticket",
        expires_at: "2026-12-28T10:20:00Z",
        idle_timeout_seconds: 900,
      }),
      json(200, { deleted: true, session_id: "cs_1234" }),
    );
    const cs = platformClient(s.fetch).cloudShell;
    const sess = await cs.createSession(PROJ, { rows: 30, cols: 120, origin: "https://my.impulse.host" });
    assert.equal(sess.session_id, "cs_1234");
    assert.equal(sess.ticket, "ics_single_use_ticket");
    assert.equal(s.calls[0]?.url.pathname, `/v1/projects/${PROJ}/cloudshell/sessions`);
    assert.deepEqual(s.calls[0]?.json, { rows: 30, cols: 120, origin: "https://my.impulse.host" });

    const closed = await cs.closeSession(PROJ, "cs_1234");
    assert.equal(closed.deleted, true);
    assert.equal(s.calls[1]?.method, "DELETE");
    assert.equal(s.calls[1]?.url.pathname, `/v1/projects/${PROJ}/cloudshell/sessions/cs_1234`);
  });

  it("constructs unified Impulse facade with optional Compute client", async () => {
    const savedCompute = process.env.COMPUTE_API_KEY;
    try {
      delete process.env.COMPUTE_API_KEY;

      const sOnly = scripted(json(200, { projects: [sampleProject] }));
      const platformOnly = new Impulse({
        platformApiKey: "impk_only",
        platformBaseUrl: BASE,
        fetch: sOnly.fetch,
      });
      assert.equal(platformOnly.compute, undefined);
      assert.equal((await platformOnly.platform.projects.list())[0]?.id, PROJ);

      const sBoth = scripted(json(200, { projects: [sampleProject] }), json(201, sandboxInfo));
      const unified = new Impulse({
        platformApiKey: "impk_unified",
        platformBaseUrl: BASE,
        computeApiKey: "ck_unified",
        computeBaseUrl: "https://api.impulse.test/compute/v1",
        fetch: sBoth.fetch,
      });
      assert.ok(unified.compute);
      const projects = await unified.platform.projects.list();
      const sbx = await unified.compute.sandboxes.create({ template: "base" });
      assert.equal(projects[0]?.slug, "acme-app");
      assert.equal(sbx.id, sandboxInfo.id);
      assert.equal(sBoth.calls[0]?.headers.get("authorization"), "Bearer impk_unified");
      assert.equal(sBoth.calls[1]?.headers.get("authorization"), "Bearer ck_unified");
    } finally {
      if (savedCompute === undefined) delete process.env.COMPUTE_API_KEY;
      else process.env.COMPUTE_API_KEY = savedCompute;
    }
  });
});
