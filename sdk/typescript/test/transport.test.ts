import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { describe, it } from "node:test";

import { Compute, ComputeConnectionError, ComputeError, ImpulseComputeError, VERSION } from "../src/index.js";
import { empty, hanging, json, problem, sandboxInfo, scripted, streamed } from "./support.js";

const base = "https://api.test/compute/v1";

function client(fetch: typeof globalThis.fetch, extra: Record<string, unknown> = {}) {
  return new Compute({ apiKey: "ck_test", baseUrl: base, fetch, ...extra });
}

describe("transport", () => {
  it("sends the key, a request ID and a user agent, and an idempotency key only on a change", async () => {
    const s = scripted(json(200, sandboxInfo), json(201, sandboxInfo));
    const c = client(s.fetch);
    await c.api.getSandbox("demo");
    await c.api.createSandbox({ template: "base" });
    const [get, post] = s.calls;
    assert.ok(get && post);
    assert.equal(get.method, "GET");
    assert.equal(get.url.href, `${base}/sandboxes/demo`);
    assert.equal(get.headers.get("authorization"), "Bearer ck_test");
    assert.match(get.headers.get("x-request-id") ?? "", /^[A-Za-z0-9._:-]{8,64}$/);
    assert.equal(get.headers.get("user-agent"), `impulse-compute-typescript/${VERSION}`);
    assert.equal(get.headers.get("accept"), "application/json");
    assert.equal(get.headers.get("idempotency-key"), null);
    assert.equal(post.method, "POST");
    assert.match(post.headers.get("idempotency-key") ?? "", /^[\x21-\x7e]{16,128}$/);
    assert.equal(post.headers.get("content-type"), "application/json");
    assert.deepEqual(post.json, { template: "base" });
    assert.notEqual(get.headers.get("x-request-id"), post.headers.get("x-request-id"));
  });

  it("keeps a call's idempotency key and request ID across its retries", async () => {
    const s = scripted(
      problem(503, "service_unavailable", { retryable: true }, { "Retry-After": "0" }),
      new TypeError("fetch failed"),
      json(201, sandboxInfo),
    );
    const sbx = await client(s.fetch).api.createSandbox({});
    assert.equal(sbx.id, sandboxInfo.id);
    assert.equal(s.calls.length, 3);
    const keys = new Set(s.calls.map((c) => c.headers.get("idempotency-key")));
    const ids = new Set(s.calls.map((c) => c.headers.get("x-request-id")));
    assert.equal(keys.size, 1);
    assert.equal(ids.size, 1);
  });

  it("uses the caller's idempotency key", async () => {
    const s = scripted(json(201, sandboxInfo));
    await client(s.fetch).api.createSandbox({}, { idempotencyKey: "my-key-0123456789abcdef" });
    assert.equal(s.calls[0]?.headers.get("idempotency-key"), "my-key-0123456789abcdef");
  });

  it("follows Retry-After, and leaves a wait over a minute to the caller", async () => {
    const s = scripted(problem(429, "rate_limited", { retryable: true }, { "Retry-After": "0" }), json(200, sandboxInfo));
    await client(s.fetch).api.getSandbox("demo");
    assert.equal(s.calls.length, 2);

    const t = scripted(problem(429, "rate_limited", { retryable: true, retry_after: 120 }, { "Retry-After": "120" }));
    const err = await client(t.fetch).api.getSandbox("demo").catch((e: unknown) => e);
    assert.ok(err instanceof ComputeError);
    assert.equal(err.code, "rate_limited");
    assert.equal(err.retryAfter, 120);
    assert.equal(t.calls.length, 1);
  });

  it("never retries what the API marks not retryable, whatever its status", async () => {
    const s = scripted(problem(429, "quota_exceeded", { retryable: false, limit: { name: "sandboxes", value: 5 } }));
    const err = await client(s.fetch).api.createSandbox({}).catch((e: unknown) => e);
    assert.ok(err instanceof ComputeError);
    assert.equal(err.code, "quota_exceeded");
    assert.deepEqual(err.limit, { name: "sandboxes", value: 5 });
    assert.equal(s.calls.length, 1);
  });

  it("retries a problem marked retryable, whatever its status", async () => {
    const s = scripted(problem(500, "internal_error", { retryable: true, retry_after: 0 }), empty());
    await client(s.fetch).api.destroySandbox("demo");
    assert.equal(s.calls.length, 2);
  });

  it("maps a problem's fields", async () => {
    const s = scripted(
      problem(422, "invalid_params", {
        detail: "the sandbox refused the path",
        request_id: "req_from_problem",
        invalid_params: [{ name: "path", code: "not_found" }],
        resource_id: "sbx_x",
        operation_id: "op_x",
      }),
    );
    const err = await client(s.fetch).api.statFile("demo", { path: "/nope" }).catch((e: unknown) => e);
    assert.ok(err instanceof ComputeError && err instanceof ImpulseComputeError);
    assert.equal(err.status, 422);
    assert.equal(err.code, "invalid_params");
    assert.equal(err.title, "invalid params");
    assert.equal(err.detail, "the sandbox refused the path");
    assert.equal(err.requestId, "req_from_problem");
    assert.deepEqual(err.invalidParams, [{ name: "path", code: "not_found" }]);
    assert.equal(err.pathReason(), "not_found");
    assert.equal(err.resourceId, "sbx_x");
    assert.equal(err.operationId, "op_x");
    assert.equal(err.retryable, false);
    assert.equal(err.attempts, 1);
    assert.match(err.message, /invalid_params: the sandbox refused the path \(422, request req_from_problem\)/);
  });

  it("makes an answer that is not a problem an unexpected_response, retried when its status may pass", async () => {
    const html = () => new Response("<html><body>Bad gateway</body></html>", { status: 502, headers: { "Content-Type": "text/html" } });
    const s = scripted(html(), html(), html());
    const err = await client(s.fetch).api.getSandbox("demo").catch((e: unknown) => e);
    assert.ok(err instanceof ComputeError);
    assert.equal(err.code, "unexpected_response");
    assert.equal(err.status, 502);
    assert.equal(err.attempts, 3);
    assert.equal(err.retryable, true);
    assert.match(err.detail ?? "", /Bad gateway/);
    assert.equal(s.calls.length, 3);
  });

  it("gives up on a connection that fails, after its retries", async () => {
    const s = scripted(new TypeError("fetch failed"), new TypeError("fetch failed"));
    const err = await client(s.fetch, { maxRetries: 1 }).api.getSandbox("demo").catch((e: unknown) => e);
    assert.ok(err instanceof ComputeConnectionError);
    assert.equal(err.attempts, 2);
    assert.equal(err.timedOut, false);
    assert.equal(s.calls.length, 2);
  });

  it("times out a call with no answer", async () => {
    const s = scripted(hanging());
    const err = await client(s.fetch, { maxRetries: 0, timeoutMs: 50 }).api.getSandbox("demo").catch((e: unknown) => e);
    assert.ok(err instanceof ComputeConnectionError);
    assert.equal(err.timedOut, true);
  });

  it("stops at once when the caller cancels", async () => {
    const s = scripted(hanging());
    const ctl = new AbortController();
    const p = client(s.fetch).api.getSandbox("demo", { signal: ctl.signal });
    ctl.abort(new Error("stop"));
    await assert.rejects(p, /stop/);
    assert.equal(s.calls.length, 1);
  });

  it("makes again a call whose answer was cut, with the same idempotency key", async () => {
    const s = scripted(streamed(['{"id":"sbx_'], { cut: true, type: "application/json" }), json(201, sandboxInfo));
    const sbx = await client(s.fetch).api.createSandbox({});
    assert.equal(sbx.name, "demo");
    assert.equal(s.calls.length, 2);
    assert.equal(s.calls[0]?.headers.get("idempotency-key"), s.calls[1]?.headers.get("idempotency-key"));
  });

  it("sends a stream once: never retried", async () => {
    const s = scripted(problem(503, "service_unavailable", { retryable: true, retry_after: 0 }));
    const body = new ReadableStream<Uint8Array>({
      start(c) {
        c.enqueue(new Uint8Array([1, 2, 3]));
        c.close();
      },
    });
    const err = await client(s.fetch).api.writeFile("demo", { path: "/f" }, body).catch((e: unknown) => e);
    assert.ok(err instanceof ComputeError);
    assert.equal(s.calls.length, 1);
    assert.deepEqual(s.calls[0]?.body, new Uint8Array([1, 2, 3]));
  });

  it("builds a query: absent values left out, the rest escaped", async () => {
    const s = scripted(json(200, { items: [], next_cursor: null }), empty());
    const c = client(s.fetch);
    await c.api.listSandboxes({ label: "team=a b", cursor: undefined, limit: 5 });
    await c.api.deleteFile("demo", { path: "/tmp/a+b", recursive: true });
    assert.equal(s.calls[0]?.url.search, "?label=team%3Da+b&limit=5");
    assert.equal(s.calls[0]?.url.searchParams.get("label"), "team=a b");
    assert.equal(s.calls[1]?.url.searchParams.get("path"), "/tmp/a+b");
    assert.equal(s.calls[1]?.url.searchParams.get("recursive"), "true");
  });

  it("escapes path parameters", async () => {
    const s = scripted(json(200, sandboxInfo));
    await client(s.fetch).api.getSandbox("a/b?c");
    assert.equal(s.calls[0]?.url.pathname, "/compute/v1/sandboxes/a%2Fb%3Fc");
  });

  it("reads its key and address from the environment", async () => {
    const saved = { key: process.env.COMPUTE_API_KEY, url: process.env.COMPUTE_API_URL };
    try {
      delete process.env.COMPUTE_API_KEY;
      assert.throws(() => new Compute({ fetch: scripted().fetch }), /COMPUTE_API_KEY/);
      process.env.COMPUTE_API_KEY = "ck_env";
      process.env.COMPUTE_API_URL = "https://elsewhere.test/v1//";
      const s = scripted(json(200, sandboxInfo));
      await new Compute({ fetch: s.fetch }).api.getSandbox("demo");
      assert.equal(s.calls[0]?.url.href, "https://elsewhere.test/v1/sandboxes/demo");
      assert.equal(s.calls[0]?.headers.get("authorization"), "Bearer ck_env");
      delete process.env.COMPUTE_API_URL;
      const t = scripted(json(200, sandboxInfo));
      await new Compute({ fetch: t.fetch }).api.getSandbox("demo");
      assert.equal(t.calls[0]?.url.href, "https://api.impulse.host/compute/v1/sandboxes/demo");
    } finally {
      for (const [k, v] of [["COMPUTE_API_KEY", saved.key], ["COMPUTE_API_URL", saved.url]] as const) {
        if (v === undefined) {
          delete process.env[k];
        } else {
          process.env[k] = v;
        }
      }
    }
  });

  it("sends the client's headers, and a call's own", async () => {
    const s = scripted(json(200, sandboxInfo));
    await client(s.fetch, { headers: { "X-Team": "a" } }).api.getSandbox("demo", { headers: { "X-Trace": "t1" } });
    assert.equal(s.calls[0]?.headers.get("x-team"), "a");
    assert.equal(s.calls[0]?.headers.get("x-trace"), "t1");
  });

  it("is the version the package says", () => {
    const pkg = JSON.parse(readFileSync(new URL("../../package.json", import.meta.url), "utf8")) as { version: string };
    assert.equal(VERSION, pkg.version);
  });
});
