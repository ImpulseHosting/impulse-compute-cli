// A smoke test of the built package on whatever runtime runs it (Node, Deno, Bun): Compute, Platform, and Impulse
// exports, a sandbox made, a command waited, a command streamed with input, a file round trip, and a Platform call
// against a fake API.
//   node test/smoke.mjs | deno run test/smoke.mjs | bun test/smoke.mjs
import { Compute, Impulse, Platform } from "../dist/esm/index.js";

const sbx = { id: "sbx_01jz0000000000000000000000", name: "smoke", template: "base", state: "running", expires_at: "2026-11-01T12:00:00Z", created_at: "2026-11-01T11:00:00Z" };
const exe = { id: "exe_01jz0000000000000000000000", state: "running", created_at: "2026-11-01T11:00:00Z" };
const proj = { id: "proj_smoke", org_id: "org_smoke", name: "Smoke App", slug: "smoke-app", status: "active" };
const files = new Map();
const input = [];

function json(status, value) {
  return new Response(JSON.stringify(value), { status, headers: { "Content-Type": "application/json" } });
}

async function fetch(url, init) {
  const u = new URL(url);
  const method = init?.method ?? "GET";
  const headers = new Headers(init?.headers);
  if (u.pathname.startsWith("/v1/")) {
    if (headers.get("authorization") !== "Bearer impk_smoke") {
      return json(401, { error: "unauthorized", code: "unauthenticated" });
    }
    if (method === "GET" && u.pathname === "/v1/projects") {
      return json(200, { projects: [proj] });
    }
    return json(404, { error: "not found", code: "not_found" });
  }
  const path = u.pathname.replace("/compute/v1", "");
  if (headers.get("authorization") !== "Bearer ck_smoke") {
    return json(401, { type: "about:blank", title: "unauthenticated", status: 401, code: "unauthenticated" });
  }
  if (method === "POST" && path === "/sandboxes") return json(201, sbx);
  if (method === "POST" && path === `/sandboxes/${sbx.id}/exec`) {
    const body = JSON.parse(init.body);
    if (body.wait) return json(201, { ...exe, state: "exited", exit_code: 0, stdout: `ran ${body.command.join(" ")}\n`, stderr: "", truncated: false });
    return json(201, { ...exe, stdin: Boolean(body.stdin) });
  }
  if (method === "POST" && path === `/sandboxes/${sbx.id}/exec/${exe.id}/input`) {
    const body = JSON.parse(init.body);
    if (body.data) input.push(atob(body.data));
    return json(200, { accepted: body.data ? atob(body.data).length : 0, written: 0, closed: Boolean(body.close) });
  }
  if (method === "GET" && path === `/sandboxes/${sbx.id}/exec/${exe.id}/output`) {
    const text = `id: 1\nevent: stdout\ndata: ${btoa("out ")}\n\nid: 2\nevent: stderr\ndata: ${btoa("err")}\n\n` +
      `event: exit\ndata: ${JSON.stringify({ ...exe, state: "exited", exit_code: 0 })}\n\n`;
    return new Response(text, { status: 200, headers: { "Content-Type": "text/event-stream" } });
  }
  if (path === `/sandboxes/${sbx.id}/files`) {
    const p = u.searchParams.get("path");
    if (method === "PUT") {
      const bytes = new Uint8Array(await new Response(init.body).arrayBuffer());
      const sum = new Uint8Array(await crypto.subtle.digest("SHA-256", bytes));
      if (headers.get("content-digest") !== `sha-256=:${btoa(String.fromCharCode(...sum))}:`) return json(422, { type: "about:blank", title: "digest", status: 422, code: "invalid_params" });
      files.set(p, bytes);
      return new Response(null, { status: 204 });
    }
    return new Response(files.get(p), { status: 200 });
  }
  return json(404, { type: "about:blank", title: "not found", status: 404, code: "resource_not_found" });
}

function check(ok, what) {
  if (!ok) {
    throw new Error(`smoke: ${what}`);
  }
}

check(typeof Compute === "function", "Compute export");
check(typeof Platform === "function", "Platform export");
check(typeof Impulse === "function", "Impulse export");

const platform = new Platform({ apiKey: "impk_smoke", baseUrl: "https://api.test", fetch });
const projects = await platform.projects.list();
check(projects.length === 1 && projects[0]?.id === proj.id, "Platform projects.list");

const impulse = new Impulse({
  platformApiKey: "impk_smoke",
  platformBaseUrl: "https://api.test",
  computeApiKey: "ck_smoke",
  computeBaseUrl: "https://api.test/compute/v1",
  fetch,
});
check(Boolean(impulse.compute) && (await impulse.platform.projects.list())[0]?.slug === proj.slug, "Impulse unified facade");

const compute = new Compute({ apiKey: "ck_smoke", baseUrl: "https://api.test/compute/v1", fetch });
const s = await compute.sandboxes.create({ template: "base", ttl: "5m" });
check(s.id === sbx.id, "the sandbox");
const waited = await s.commands.run("echo hi");
check(waited.stdout === "ran /bin/sh -c echo hi\n" && waited.exitCode === 0, "a command that waits");
const seen = [];
const streamed = await s.commands.run(["cat"], { stdin: "héllo", onStdout: (t) => seen.push(t) });
check(streamed.stdout === "out " && streamed.stderr === "err" && seen.join("") === "out ", "a command streamed");
check(new TextDecoder().decode(Uint8Array.from(input.join(""), (c) => c.charCodeAt(0))) === "héllo", "its input");
await s.files.write("/tmp/a.txt", "contents ✓");
check((await s.files.readText("/tmp/a.txt")) === "contents ✓", "a file round trip");
console.log("smoke ok");
