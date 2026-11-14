import assert from "node:assert/strict";
import { describe, it } from "node:test";

import {
  Compute,
  ComputeConnectionError,
  ComputeError,
  OperationFailedError,
  OperationTimeoutError,
  PREVIEW_TOKEN_HEADER,
  readEvents,
} from "../src/index.js";
import type { ServerEvent } from "../src/index.js";
import { empty, json, problem, sandbox, sandboxInfo, scripted, streamed } from "./support.js";

const base = "https://api.test/compute/v1";
const sbxPath = `/compute/v1/sandboxes/${sandboxInfo.id}`;

async function events(chunks: (string | Uint8Array)[], idleMs = 1000): Promise<ServerEvent[]> {
  const out: ServerEvent[] = [];
  const res = streamed(chunks);
  for await (const ev of readEvents(res.body as ReadableStream<Uint8Array>, idleMs)) {
    out.push(ev);
  }
  return out;
}

describe("event streams", () => {
  it("reads ids, types, data lines and comments", async () => {
    const got = await events([": hello\n\n", "id: 7\nevent: stdout\ndata: YQ==\n\n", "data: one\ndata: two\n\n", "event: exit\ndata:{}\n\n"]);
    assert.deepEqual(got, [
      { event: "stdout", data: "YQ==", id: "7" },
      { event: "message", data: "one\ntwo", id: undefined },
      { event: "exit", data: "{}", id: undefined },
    ]);
  });

  it("reads lines split anywhere, ended by LF, CRLF or CR", async () => {
    const text = "id: 1\r\nevent: a\r\ndata: x\r\n\r\nid: 2\revent: b\rdata: y\r\rid: 3\nevent: c\ndata: z\n\n";
    const whole = await events([text]);
    const bytes = new TextEncoder().encode(text);
    const split = await events([...bytes].map((b) => new Uint8Array([b])));
    const expected = [
      { event: "a", data: "x", id: "1" },
      { event: "b", data: "y", id: "2" },
      { event: "c", data: "z", id: "3" },
    ];
    assert.deepEqual(whole, expected);
    assert.deepEqual(split, expected);
  });

  it("drops an event without data, and one the stream cut before its blank line", async () => {
    assert.deepEqual(await events(["event: ping\n\n", "id: 1\nevent: stdout\ndata: YQ=="]), []);
  });

  it("gives up a stream that sends nothing for too long", async () => {
    const body = new ReadableStream<Uint8Array>({ pull: () => new Promise(() => undefined) });
    await assert.rejects(async () => {
      for await (const _ of readEvents(body, 30)) {
        // nothing arrives
      }
    }, /nothing arrived/);
  });
});

describe("files", () => {
  it("writes text with its SHA-256, and reads bytes back", async () => {
    const s = scripted(empty(), new Response(new Uint8Array([104, 105]), { status: 200 }));
    const sb = sandbox(s.fetch);
    await sb.files.write("/srv/app/a.txt", "hi", { user: "app" });
    const w = s.calls[0];
    assert.equal(w?.method, "PUT");
    assert.equal(w?.url.pathname, `${sbxPath}/files`);
    assert.equal(w?.url.searchParams.get("path"), "/srv/app/a.txt");
    assert.equal(w?.url.searchParams.get("user"), "app");
    assert.equal(w?.headers.get("content-type"), "application/octet-stream");
    // sha-256("hi"), base64
    assert.equal(w?.headers.get("content-digest"), "sha-256=:j0NDRmSPa5bfid2pAcUXaxCm2Dlh3TwayItZstwyeqQ=:");
    assert.ok(w?.headers.get("idempotency-key"));
    assert.deepEqual(w?.body, new Uint8Array([104, 105]));
    assert.equal(await sb.files.readText("/srv/app/a.txt"), "hi");
  });

  it("sends a stream without a digest", async () => {
    const s = scripted(empty());
    const body = new ReadableStream<Uint8Array>({
      start(c) {
        c.enqueue(new Uint8Array([1]));
        c.close();
      },
    });
    await sandbox(s.fetch).files.write("/f", body);
    assert.equal(s.calls[0]?.headers.get("content-digest"), null);
  });

  it("reads a file again when its transfer was cut", async () => {
    const cut = () => streamed(["par"], { cut: true, type: "application/octet-stream" });
    const s = scripted(cut(), new Response("whole", { status: 200 }));
    assert.equal(await sandbox(s.fetch).files.readText("/f"), "whole");
    assert.equal(s.calls.length, 2);

    const t = scripted(cut(), cut());
    const err = await sandbox(t.fetch, 1).files.read("/f").catch((e: unknown) => e);
    assert.ok(err instanceof ComputeConnectionError);
    assert.equal(err.attempts, 2);
  });

  it("says whether a path exists", async () => {
    const entry = { name: "a", path: "/a", type: "file", size_bytes: 2, mode: 420, uid: 0, gid: 0, owner: "root", group: "root", modified_at: "2026-11-01T10:00:00.123456789Z", symlink_target: null };
    const s = scripted(
      json(200, entry),
      problem(422, "invalid_params", { invalid_params: [{ name: "path", code: "not_found" }] }),
      problem(422, "invalid_params", { invalid_params: [{ name: "path", code: "permission_denied" }] }),
    );
    const sb = sandbox(s.fetch);
    assert.equal(await sb.files.exists("/a"), true);
    assert.equal(await sb.files.exists("/b"), false);
    const err = await sb.files.exists("/root/c").catch((e: unknown) => e);
    assert.ok(err instanceof ComputeError);
    assert.equal(err.pathReason(), "permission_denied");
  });

  it("lists a directory as FileInfo", async () => {
    const s = scripted(
      json(200, {
        path: "/srv",
        entries: [{ name: "l", path: "/srv/l", type: "symlink", size_bytes: 4, mode: 511, uid: 1000, gid: 1000, owner: "app", group: "app", modified_at: "2026-11-01T10:00:00Z", symlink_target: "/etc" }],
        unlisted: 1,
        partial: false,
      }),
    );
    const l = await sandbox(s.fetch).files.list("/srv");
    assert.equal(l.unlisted, 1);
    assert.equal(l.partial, false);
    assert.deepEqual(l.entries[0], {
      name: "l",
      path: "/srv/l",
      type: "symlink",
      size: 4,
      mode: 511,
      uid: 1000,
      gid: 1000,
      owner: "app",
      group: "app",
      modifiedAt: new Date("2026-11-01T10:00:00Z"),
      symlinkTarget: "/etc",
    });
  });

  it("removes, makes and renames", async () => {
    const s = scripted(empty(), json(201, { created: true }), empty());
    const sb = sandbox(s.fetch);
    await sb.files.remove("/d", { recursive: true });
    assert.equal(await sb.files.mkdir("/d/e", { parents: false }), true);
    await sb.files.rename("/a", "/b", { overwrite: false });
    assert.equal(s.calls[0]?.method, "DELETE");
    assert.equal(s.calls[0]?.url.search, "?path=%2Fd&recursive=true");
    assert.deepEqual(s.calls[1]?.json, { path: "/d/e", parents: false });
    assert.deepEqual(s.calls[2]?.json, { from: "/a", to: "/b", overwrite: false });
  });
});

describe("ports", () => {
  const exposed = { port: 3000, url: "https://3000-demo.sbx.impulse.run", public: false, created_at: "2026-11-01T11:00:00Z", access_token: "tok_1", token_expires_at: "2026-11-01T12:00:00Z" };

  it("exposes a port, with the header its token goes in", async () => {
    const s = scripted(json(201, exposed));
    const p = await sandbox(s.fetch).ports.expose(3000, { tokenTtl: 3_600_000 });
    assert.deepEqual(s.calls[0]?.json, { port: 3000, token_ttl: "3600s" });
    assert.equal(p.url, exposed.url);
    assert.equal(p.accessToken, "tok_1");
    assert.deepEqual(p.tokenExpiresAt, new Date("2026-11-01T12:00:00Z"));
    assert.deepEqual(p.headers(), { [PREVIEW_TOKEN_HEADER]: "tok_1" });
    assert.equal(PREVIEW_TOKEN_HEADER, "Impulse-Preview-Token");
  });

  it("recovers a token its retry was told was already issued, by rotating it", async () => {
    const s = scripted(
      new TypeError("fetch failed"),
      problem(409, "secret_already_issued"),
      json(200, { ...exposed, access_token: "tok_2" }),
    );
    const p = await sandbox(s.fetch).ports.expose(3000, { tokenTtl: "1h" });
    assert.equal(p.accessToken, "tok_2");
    assert.equal(s.calls[2]?.url.pathname, `${sbxPath}/ports/3000/actions/rotate-token`);
    assert.deepEqual(s.calls[2]?.json, { token_ttl: "1h" });
    assert.notEqual(s.calls[2]?.headers.get("idempotency-key"), s.calls[1]?.headers.get("idempotency-key"));
  });

  it("never recovers on a first attempt: the caller's key was used before", async () => {
    const s = scripted(problem(409, "secret_already_issued"));
    const err = await sandbox(s.fetch).ports.expose(3000).catch((e: unknown) => e);
    assert.ok(err instanceof ComputeError);
    assert.equal(err.code, "secret_already_issued");
    assert.equal(s.calls.length, 1);
  });

  it("lists, rotates and unexposes", async () => {
    const pub = { port: 8080, url: "https://8080-demo.sbx.impulse.run", public: true, created_at: "2026-11-01T11:00:00Z" };
    const s = scripted(json(200, { items: [pub] }), json(200, { ...exposed, access_token: "tok_3" }), empty());
    const sb = sandbox(s.fetch);
    const [p] = await sb.ports.list();
    assert.equal(p?.public, true);
    assert.equal(p?.accessToken, undefined);
    assert.deepEqual(p?.headers(), {});
    assert.equal((await sb.ports.rotateToken(3000)).accessToken, "tok_3");
    assert.deepEqual(s.calls[1]?.json, {});
    await sb.ports.unexpose(3000);
    assert.equal(s.calls[2]?.method, "DELETE");
  });
});

describe("sandboxes", () => {
  function compute(fetch: typeof globalThis.fetch) {
    return new Compute({ apiKey: "ck_test", baseUrl: base, fetch });
  }

  it("creates one from the API's fields", async () => {
    const s = scripted(json(201, sandboxInfo));
    const sb = await compute(s.fetch).sandboxes.create({
      template: "node",
      name: "demo",
      ttl: 90_500,
      idleSuspend: null,
      vcpu: 2,
      memoryMb: 1024,
      env: { A: "1" },
      secrets: ["DB_URL"],
      firewallPolicy: "open",
      labels: { team: "a" },
      idempotencyKey: "create-demo-0123456789",
    });
    assert.deepEqual(s.calls[0]?.json, {
      template: "node",
      name: "demo",
      ttl: "91s",
      idle_suspend: null,
      vcpu: 2,
      memory_mb: 1024,
      env: { A: "1" },
      secrets: ["DB_URL"],
      firewall_policy: "open",
      labels: { team: "a" },
    });
    assert.equal(s.calls[0]?.headers.get("idempotency-key"), "create-demo-0123456789");
    assert.equal(sb.id, sandboxInfo.id);
    assert.equal(sb.state, "running");
    assert.deepEqual(sb.expiresAt, new Date("2026-11-01T12:00:00Z"));
  });

  it("creates a scoped one: its grant and what it acts as", async () => {
    const scoped = {
      ...sandboxInfo,
      bindings: [{ binding: "agent-data", prefix: "runs/1/", access: "read_only", generation: "3" }],
      act_as: { auth_binding: "users", user_id: "user-1", expires_at: "2026-11-01T11:30:00Z" },
    };
    const s = scripted(json(201, scoped), json(201, sandboxInfo));
    const c = compute(s.fetch);
    const sb = await c.sandboxes.create({
      grant: { binding: "agent-data", prefix: "runs/1/" },
      actAs: { authBinding: "users", userAccessToken: "eyJ.token" },
    });
    assert.deepEqual(s.calls[0]?.json, {
      bindings: [{ binding: "agent-data", prefix: "runs/1/" }],
      act_as: { auth_binding: "users", user_access_token: "eyJ.token" },
    });
    assert.deepEqual(sb.grant, scoped.bindings[0]);
    assert.deepEqual(sb.actAs, scoped.act_as);
    await c.sandboxes.create({ grant: { binding: "agent-data", prefix: "runs/2/", access: "read_write" } });
    assert.deepEqual(s.calls[1]?.json, { bindings: [{ binding: "agent-data", prefix: "runs/2/", access: "read_write" }] });
  });

  it("replaces and drops what it acts as", async () => {
    const acting = { ...sandboxInfo, act_as: { auth_binding: "users", user_id: "user-1", expires_at: "2026-11-01T11:30:00Z" } };
    const s = scripted(
      json(200, acting),
      json(200, { ...acting, act_as: { ...acting.act_as, expires_at: "2026-11-01T11:50:00Z" } }),
      json(200, { ...acting, act_as: { ...acting.act_as, expires_at: null } }),
      json(200, acting),
    );
    const sb = await compute(s.fetch).sandboxes.get("demo");
    await sb.replaceActAs("eyJ.fresh", { idempotencyKey: "replace-0123456789abcdef" });
    assert.deepEqual(s.calls[1]?.json, { auth_binding: "users", user_access_token: "eyJ.fresh" });
    assert.equal(s.calls[1]?.headers.get("idempotency-key"), "replace-0123456789abcdef");
    assert.equal(sb.actAs?.expires_at, "2026-11-01T11:50:00Z");
    await sb.dropActAs();
    assert.equal(sb.actAs?.expires_at, null);
    await sb.replaceActAs("eyJ.other", { authBinding: "staff" });
    assert.deepEqual(s.calls[3]?.json, { auth_binding: "staff", user_access_token: "eyJ.other" });
    assert.deepEqual(
      s.calls.map((c) => `${c.method} ${c.url.pathname.replace(sbxPath, "~").replace("/compute/v1/sandboxes/demo", "demo")}`),
      ["GET demo", "PUT ~/act_as", "DELETE ~/act_as", "PUT ~/act_as"],
    );
    // A sandbox made without act_as: refused before anything is sent.
    const none = scripted();
    const plain = sandbox(none.fetch);
    assert.equal(plain.actAs, null);
    assert.equal(plain.grant, undefined);
    await assert.rejects(() => plain.replaceActAs("eyJ.x"), TypeError);
    assert.equal(none.calls.length, 0);
  });

  it("lists every page", async () => {
    const one = { ...sandboxInfo, id: "sbx_1", name: "one" };
    const two = { ...sandboxInfo, id: "sbx_2", name: "two" };
    const s = scripted(json(200, { items: [one], next_cursor: "c1" }), json(200, { items: [two], next_cursor: null }));
    const names: string[] = [];
    for await (const sb of compute(s.fetch).sandboxes.list({ label: "team=a", pageSize: 1 })) {
      names.push(sb.name);
    }
    assert.deepEqual(names, ["one", "two"]);
    assert.equal(s.calls[0]?.url.search, "?limit=1&label=team%3Da");
    assert.equal(s.calls[1]?.url.searchParams.get("cursor"), "c1");
  });

  it("follows the sandbox through its life", async () => {
    const s = scripted(
      json(200, sandboxInfo),
      json(200, { ...sandboxInfo, state: "suspended" }),
      json(200, sandboxInfo),
      json(200, { ...sandboxInfo, expires_at: "2026-11-01T13:00:00Z" }),
      empty(),
    );
    const sb = await compute(s.fetch).sandboxes.get("demo");
    assert.equal((await sb.suspend()).state, "suspended");
    assert.equal((await sb.resume()).state, "running");
    await sb.extend("1h");
    assert.deepEqual(s.calls[3]?.json, { ttl: "1h" });
    assert.deepEqual(sb.expiresAt, new Date("2026-11-01T13:00:00Z"));
    await sb.destroy();
    assert.deepEqual(
      s.calls.map((c) => `${c.method} ${c.url.pathname.replace(sbxPath, "~").replace("/compute/v1/sandboxes/demo", "demo")}`),
      ["GET demo", "POST ~/actions/suspend", "POST ~/actions/resume", "POST ~/actions/extend", "DELETE ~"],
    );
  });

  it("throws the API's 404", async () => {
    const s = scripted(problem(404, "resource_not_found", { detail: "no such sandbox" }));
    const err = await compute(s.fetch).sandboxes.get("gone").catch((e: unknown) => e);
    assert.ok(err instanceof ComputeError);
    assert.equal(err.status, 404);
    assert.equal(err.code, "resource_not_found");
  });
});

describe("operations and templates", () => {
  const op = (state: string, extra: Record<string, unknown> = {}) => ({
    id: "op_1",
    kind: "template.build",
    state,
    terminal: state === "succeeded" || state === "failed",
    accepted_at: "2026-11-01T11:00:00Z",
    updated_at: "2026-11-01T11:00:00Z",
    ...extra,
  });

  it("builds a template and waits for it", async () => {
    const tpl = { name: "py", kind: "custom", state: "ready", user: "root" };
    const s = scripted(json(202, op("queued")), json(200, op("running")), json(200, op("succeeded")), json(200, tpl));
    const t = await new Compute({ apiKey: "ck_test", baseUrl: base, fetch: s.fetch }).templates.build({ name: "py", upload: "upl_1", dockerfilePath: "docker/Dockerfile", timeoutMs: 5000 });
    assert.deepEqual(s.calls[0]?.json, { name: "py", source: { upload: "upl_1", dockerfile_path: "docker/Dockerfile" } });
    assert.equal(s.calls[1]?.url.pathname, "/compute/v1/operations/op_1");
    assert.equal(t.state, "ready");
  });

  it("refuses a build from both an upload and an image, or neither", async () => {
    const c = new Compute({ apiKey: "ck_test", baseUrl: base, fetch: scripted().fetch });
    await assert.rejects(c.templates.build({ name: "x" }), TypeError);
    await assert.rejects(c.templates.build({ name: "x", upload: "u", image: "i" }), TypeError);
  });

  it("says why an operation failed, and when a wait ran out", async (t) => {
    const s = scripted(json(200, op("failed", { reason_code: "build_failed" })));
    const c = new Compute({ apiKey: "ck_test", baseUrl: base, fetch: s.fetch });
    const err = await c.operations.wait("op_1").catch((e: unknown) => e);
    assert.ok(err instanceof OperationFailedError);
    assert.equal(err.reasonCode, "build_failed");

    // A wait that runs out raises OperationTimeoutError with the operation as it last read it. How many polls fit
    // before the deadline is the clock's: a fast runner's can stand still across a 1 ms sleep and a local answer, so
    // the wait polls again. Here it stands still until the second poll's answer, then is past the deadline; every
    // poll is answered, each answer its own.
    let polls = 0;
    const stamp = (n: number) => `2026-11-01T11:00:${String(n).padStart(2, "0")}Z`;
    const running = (async () => json(200, op("running", { updated_at: stamp(++polls) }))) as typeof globalThis.fetch;
    const t0 = Date.now();
    t.mock.method(Date, "now", () => (polls < 2 ? t0 : t0 + 1000));
    const late = await new Compute({ apiKey: "ck_test", baseUrl: base, fetch: running }).operations.wait(op("running") as never, { timeoutMs: 1 }).catch((e: unknown) => e);
    assert.ok(late instanceof OperationTimeoutError, String(late));
    assert.equal(polls, 2);
    assert.equal(late.operation.state, "running");
    assert.equal(late.operation.updated_at, stamp(2));
  });
});
