// The TypeScript SDK's live suite: the built package against a real Compute API, its guests and its gateway.
// It makes what it needs, checks it, and destroys it; "live suite passed" is its last line when all of it held.
//
//   COMPUTE_API_KEY, COMPUTE_API_URL      the key and the API
//   COMPUTE_LIVE_GATEWAY                  host:port of the preview gateway (a preview URL's host is sent as SNI)
//   COMPUTE_LIVE_CA                       the gateway certificate's PEM, to trust
//   COMPUTE_LIVE_NODE_CONTEXT             a .tgz holding setup.sh and node/Dockerfile, to build the node template from
import { createHash, randomBytes } from "node:crypto";
import { readFileSync } from "node:fs";
import https from "node:https";
import { inspect } from "node:util";

import { CommandExitError, Compute, ComputeError } from "../dist/esm/index.js";

const run = randomBytes(4).toString("hex");
const compute = new Compute();
const made = [];
let failed = false;

const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
const step = (what) => console.log(`live: ${what}`);

function check(ok, what, detail) {
  if (!ok) {
    throw new Error(detail === undefined ? what : `${what}: ${inspect(detail, { depth: 4 })}`);
  }
}

async function eventually(what, withinMs, attempt) {
  const end = Date.now() + withinMs;
  let last;
  while (Date.now() < end) {
    try {
      last = await attempt();
      if (last.ok) {
        return last;
      }
    } catch (err) {
      last = err;
    }
    await sleep(300);
  }
  throw new Error(`${what}: ${inspect(last, { depth: 4 })}`);
}

/** A GET of a preview URL, through the gateway. */
function gateway(url, headers = {}) {
  const u = new URL(url);
  const [host, port] = process.env.COMPUTE_LIVE_GATEWAY.split(":");
  return new Promise((resolve, reject) => {
    const req = https.request(
      { host, port: Number(port), servername: u.hostname, path: u.pathname + u.search, method: "GET", headers: { Host: u.host, ...headers }, ca: readFileSync(process.env.COMPUTE_LIVE_CA), timeout: 15_000 },
      (res) => {
        let body = "";
        res.setEncoding("utf8");
        res.on("data", (c) => (body += c));
        res.on("end", () => resolve({ status: res.statusCode, body }));
      },
    );
    req.on("timeout", () => req.destroy(new Error("no answer within 15 s")));
    req.on("error", reject);
    req.end();
  });
}

const t0 = Date.now();
try {
  step("a sandbox that is not there is a 404, as a ComputeError");
  try {
    await compute.sandboxes.get(`sdk-none-${run}`);
    check(false, "a sandbox that is not there was found");
  } catch (err) {
    check(err instanceof ComputeError && err.status === 404 && err.code === "resource_not_found" && Boolean(err.requestId), "the 404", err);
  }

  step("the node template, built through the SDK from the built-in's Dockerfile");
  const context = readFileSync(process.env.COMPUTE_LIVE_NODE_CONTEXT);
  const up = await compute.api.createUpload({ size_bytes: context.length, sha256: createHash("sha256").update(context).digest("hex"), content_type: "application/gzip" });
  const put = await fetch(up.put_url, { method: "PUT", body: context, headers: up.put_headers ?? {} });
  check(put.ok, "the upload's PUT", put.status);
  const tpl = await compute.templates.build({ name: "sdk-node", upload: up.id, dockerfilePath: "node/Dockerfile", user: "user", description: "node, built by the SDK's live suite", timeoutMs: 20 * 60_000 });
  check(tpl.state === "ready" && tpl.kind === "custom" && tpl.user === "user", "the template", tpl);
  const names = (await compute.templates.list()).map((t) => t.name);
  check(names.includes("base") && names.includes("sdk-node"), "the templates", names);
  step(`  built in ${Math.round((Date.now() - t0) / 1000)} s`);

  step("sandboxes from base and from node");
  const base = await compute.sandboxes.create({ template: "base", name: `sdk-ts-base-${run}`, ttl: "20m", labels: { sdk: run } });
  made.push(base);
  const node = await compute.sandboxes.create({ template: "sdk-node", name: `sdk-ts-node-${run}`, ttl: "20m", labels: { sdk: run } });
  made.push(node);
  check(base.state === "running" && node.state === "running" && node.template === "sdk-node", "the sandboxes", [base.info, node.info]);

  step("a command waited");
  let r = await base.commands.run("echo hello; echo oops >&2; exit 3");
  check(r.exitCode === 3 && r.stdout === "hello\n" && r.stderr === "oops\n" && r.state === "exited" && !r.truncated, "the command", r);
  try {
    await base.commands.run("exit 4", { check: true });
    check(false, "check let exit 4 through");
  } catch (err) {
    check(err instanceof CommandExitError && err.exitCode === 4, "CommandExitError", err);
  }
  r = await node.commands.run(["node", "-e", "console.log(process.version)"]);
  check(r.exitCode === 0 && r.stdout.startsWith("v24."), "node's version", r);

  step("a command streamed, with input of more than one write");
  const input = "héllo wörld\n".repeat(60_000);
  const seen = [];
  r = await base.commands.run("cat; echo done >&2", { stdin: input, onStdout: (t) => seen.push(t) });
  check(r.exitCode === 0 && r.stdout === input && seen.join("") === input && r.stderr === "done\n" && !r.truncated, "the streamed command",
    { exit: r.exitCode, stdout: r.stdout.length, seen: seen.join("").length, want: input.length, stderr: r.stderr, truncated: r.truncated });

  step("input written whole, and the command working on after it ends");
  r = await base.commands.run("cat > /tmp/sdk-in; sleep 1; wc -c < /tmp/sdk-in", { stdin: input });
  check(r.state === "exited" && r.exitCode === 0 && r.stdout.trim() === String(Buffer.byteLength(input)), "a command that works on after its input", r.exec);

  step("a disconnect, and a later wait that resumes");
  const later = await base.commands.start("echo early; sleep 2; echo late");
  for await (const ev of later) {
    if (ev.type === "stdout") {
      break;
    }
  }
  await later.disconnect();
  r = await later.wait();
  check(r.exitCode === 0 && r.stdout.includes("late"), "the command's end after a disconnect", r);

  step("a signal");
  const sleeper = await base.commands.start(["sleep", "300"]);
  await sleep(500);
  await sleeper.kill("INT");
  r = await sleeper.wait();
  check(r.state === "killed" && r.signal === "INT" && r.exitCode === null, "the signalled command", r.exec);

  step("a terminal, resized");
  const term = await base.commands.start("stty size; read line; stty size; echo got $line", { tty: { rows: 30, cols: 100 }, stdin: true });
  let shown = "";
  for await (const ev of term) {
    if (ev.type === "stdout") {
      shown += new TextDecoder().decode(ev.data);
    }
    if (shown.includes("30 100")) {
      break;
    }
  }
  await term.resize(40, 120);
  await term.sendStdin("hi\n");
  r = await term.wait();
  check(r.exitCode === 0 && r.stdout.includes("30 100") && r.stdout.includes("40 120") && r.stdout.includes("got hi"), "the terminal", r);

  step("a file round trip, with its digest");
  const blob = randomBytes(300 * 1024);
  await base.files.write("/tmp/sdk/blob.bin", blob);
  check(Buffer.compare(Buffer.from(await base.files.read("/tmp/sdk/blob.bin")), blob) === 0, "the bytes read back");
  const chunks = [];
  for await (const c of await base.files.readStream("/tmp/sdk/blob.bin")) {
    chunks.push(Buffer.from(c));
  }
  check(Buffer.compare(Buffer.concat(chunks), blob) === 0, "the bytes streamed back");
  await base.files.write("notes/ünïcode.txt", "text ✓\n");
  check((await base.files.readText("notes/ünïcode.txt")) === "text ✓\n", "text, relative to the home");

  step("a body with a wrong digest is refused, and changes nothing");
  try {
    await compute.api.writeFile(base.id, { path: "/tmp/sdk/blob.bin" }, new Uint8Array([1, 2, 3]), {
      contentDigest: `sha-256=:${createHash("sha256").update("something else").digest("base64")}:`,
    });
    check(false, "a body with a wrong digest was taken");
  } catch (err) {
    check(err instanceof ComputeError && err.status === 422, "the refusal", err);
  }
  check(Buffer.compare(Buffer.from(await base.files.read("/tmp/sdk/blob.bin")), blob) === 0, "the file after the refusal");

  step("a directory listed, renamed and removed");
  check((await base.files.mkdir("/tmp/sdk/dir/sub")) === true, "a directory made");
  check((await base.files.mkdir("/tmp/sdk/dir/sub")) === false, "a directory made again");
  await base.files.write("/tmp/sdk/dir/a.txt", "a");
  await base.files.write("/tmp/sdk/dir/sub/b.txt", "bb");
  const listing = await base.files.list("/tmp/sdk/dir");
  check(listing.entries.map((e) => `${e.name}:${e.type}`).join(" ") === "a.txt:file sub:dir" && !listing.partial, "the listing", listing);
  const info = await base.files.stat("/tmp/sdk/dir/sub/b.txt");
  check(info.size === 2 && info.type === "file" && info.modifiedAt instanceof Date, "the stat", info);
  await base.files.rename("/tmp/sdk/dir", "/tmp/sdk/moved");
  check(!(await base.files.exists("/tmp/sdk/dir")) && (await base.files.exists("/tmp/sdk/moved/sub/b.txt")), "the rename");
  await base.files.remove("/tmp/sdk/moved", { recursive: true });
  check(!(await base.files.exists("/tmp/sdk/moved")), "the removal");
  try {
    await base.files.read("/tmp/sdk/moved/a.txt");
    check(false, "a removed file was read");
  } catch (err) {
    check(err instanceof ComputeError && err.pathReason() === "not_found", "reading a removed file", err);
  }

  step("a preview: exposed, reached with its token, rotated, unexposed");
  const server = await node.commands.start(["node", "-e", "require('http').createServer((q, s) => s.end('sdk ' + q.url)).listen(3000)"]);
  const p = await node.ports.expose(3000, { tokenTtl: "15m" });
  check(p.url.startsWith("https://3000-") && !p.public && Boolean(p.accessToken) && p.tokenExpiresAt instanceof Date, "the preview", p);
  await eventually("the app through the gateway", 30_000, async () => {
    const g = await gateway(`${p.url}/hi`, p.headers());
    return { ok: g.status === 200 && g.body === "sdk /hi", g };
  });
  const anon = await gateway(`${p.url}/hi`);
  check(anon.status === 401, "a request without the token", anon);
  const q = await node.ports.rotateToken(3000);
  check(Boolean(q.accessToken) && q.accessToken !== p.accessToken, "the new token", q);
  await eventually("the new token let in", 10_000, async () => {
    const g = await gateway(`${q.url}/x`, q.headers());
    return { ok: g.status === 200, g };
  });
  await eventually("the old token refused", 10_000, async () => {
    const g = await gateway(`${p.url}/x`, p.headers());
    return { ok: g.status === 401, g };
  });
  const ports = await node.ports.list();
  check(ports.length === 1 && ports[0].port === 3000 && ports[0].accessToken === undefined, "the ports", ports);
  await node.ports.unexpose(3000);
  await eventually("the unexposed port refused", 10_000, async () => {
    const g = await gateway(`${q.url}/x`, q.headers());
    return { ok: g.status === 404, g };
  });
  check((await node.ports.list()).length === 0, "no ports left");
  await server.kill("TERM");
  r = await server.wait();
  check(r.state === "killed" && r.signal === "TERM", "the server's end", r.exec);

  step("a suspend and a resume, memory kept");
  await base.commands.run("echo kept > /dev/shm/sdk-state");
  check((await base.suspend()).state === "suspended", "suspended", base.info);
  check((await base.resume()).state === "running", "resumed", base.info);
  check((await base.files.readText("/dev/shm/sdk-state")) === "kept\n", "memory after the resume");

  step("an extension");
  const before = base.expiresAt.getTime();
  await base.extend("40m");
  check(base.expiresAt.getTime() > before, "the new expiry", [before, base.info.expires_at]);

  step("a list across pages");
  const listed = [];
  for await (const s of compute.sandboxes.list({ label: `sdk=${run}`, pageSize: 1 })) {
    listed.push(s.name);
  }
  check(listed.sort().join(" ") === [base.name, node.name].sort().join(" "), "the sandboxes listed", listed);

  step("the environment");
  const environment = await compute.environment();
  check(environment.state === "active", "the environment", environment);
} catch (err) {
  failed = true;
  console.error("live: FAILED", err);
} finally {
  for (const s of made) {
    try {
      await s.destroy();
    } catch (err) {
      failed = true;
      console.error("live: destroying", s.id, err);
    }
  }
}

try {
  step("none left");
  await eventually("the sandboxes gone", 120_000, async () => {
    const left = [];
    for await (const s of compute.sandboxes.list({ label: `sdk=${run}` })) {
      left.push(`${s.name}:${s.state}`);
    }
    return { ok: left.length === 0, left };
  });
} catch (err) {
  failed = true;
  console.error("live: FAILED", err);
}
if (failed) {
  process.exit(1);
}
console.log(`live suite passed (${Math.round((Date.now() - t0) / 1000)} s)`);
