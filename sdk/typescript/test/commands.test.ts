import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { Api, CommandExitError, ComputeError, DisconnectedError, Sandbox, Transport } from "../src/index.js";
import type { SandboxInfo } from "../src/index.js";
import { empty, execInfo, exitEvent, json, problem, record, routed, sandbox, sandboxInfo, scripted, streamed } from "./support.js";

const exe = execInfo().id;
const sbx = "sbx_01jz0000000000000000000000";

describe("commands.run", () => {
  it("waits in one call, a string under /bin/sh -c", async () => {
    const s = scripted(json(201, execInfo({ state: "exited", exit_code: 0, stdout: "hi\n", stderr: "", truncated: false })));
    const r = await sandbox(s.fetch).commands.run("echo hi", { cwd: "/srv", env: { A: "1" }, user: "app", timeoutMs: 10_000 });
    assert.deepEqual(s.calls[0]?.json, { command: ["/bin/sh", "-c", "echo hi"], cwd: "/srv", env: { A: "1" }, user: "app", wait: true, timeout_seconds: 10 });
    assert.equal(s.calls[0]?.url.pathname, `/compute/v1/sandboxes/${sbx}/exec`);
    assert.equal(r.exitCode, 0);
    assert.equal(r.stdout, "hi\n");
    assert.equal(r.stderr, "");
    assert.equal(r.state, "exited");
    assert.equal(r.truncated, false);
  });

  it("runs an array as it is", async () => {
    const s = scripted(json(201, execInfo({ state: "exited", exit_code: 0, stdout: "", stderr: "" })));
    await sandbox(s.fetch).commands.run(["ls", "-la", "a b"]);
    assert.deepEqual((s.calls[0]?.json as { command: string[] }).command, ["ls", "-la", "a b"]);
  });

  it("gives a command that waits as long as it may run, past the client's timeout", async () => {
    // Answered after 150 ms, unless the call is aborted first (as fetch is).
    const s = scripted(
      (_call, signal) =>
        new Promise<Response>((resolve, reject) => {
          const timer = setTimeout(() => resolve(json(201, execInfo({ state: "exited", exit_code: 0, stdout: "slow\n", stderr: "" }))), 150);
          signal?.addEventListener("abort", () => {
            clearTimeout(timer);
            reject(signal.reason);
          });
        }),
    );
    const transport = new Transport({ apiKey: "ck_test", baseUrl: "https://api.test/compute/v1", fetch: s.fetch, timeoutMs: 50, maxRetries: 0 });
    const sb = new Sandbox({ api: new Api(transport), transport }, sandboxInfo as SandboxInfo);
    assert.equal((await sb.commands.run("sleep 0.1")).stdout, "slow\n");
  });

  it("streams a command longer than the API waits for one", async () => {
    const s = scripted(json(201, execInfo()), streamed([record(1, "stdout", "x"), exitEvent(execInfo({ state: "exited", exit_code: 0 }))]));
    const r = await sandbox(s.fetch).commands.run("long", { timeoutMs: 7_200_000 });
    assert.deepEqual(s.calls[0]?.json, { command: ["/bin/sh", "-c", "long"], timeout_seconds: 7200 });
    assert.equal(r.stdout, "x");
  });

  it("keeps up to 1 MiB of each stream, and says so past it", async () => {
    const big = "y".repeat(700 * 1024);
    const s = scripted(json(201, execInfo()), streamed([record(1, "stdout", big), record(2, "stdout", big), exitEvent(execInfo({ state: "exited", exit_code: 0 }))]));
    let seen = 0;
    const r = await sandbox(s.fetch).commands.run("x", { onStdout: (t) => (seen += t.length) });
    assert.equal(r.stdout.length, 1 << 20);
    assert.equal(seen, 2 * big.length);
    assert.equal(r.truncated, true);
  });

  it("says truncated when a retry's answer has lost the output to its first attempt", async () => {
    const s = scripted(new TypeError("fetch failed"), json(201, execInfo({ state: "exited", exit_code: 0, stdout: null, stderr: null })));
    const r = await sandbox(s.fetch).commands.run("true");
    assert.equal(r.truncated, true);
    assert.equal(r.stdout, "");
    assert.equal(s.calls[0]?.headers.get("idempotency-key"), s.calls[1]?.headers.get("idempotency-key"));
  });

  it("leaves a non-zero exit to the result, unless checked", async () => {
    const failed = () => json(201, execInfo({ state: "exited", exit_code: 3, stdout: "", stderr: "boom\n" }));
    const s = scripted(failed(), failed());
    const sb = sandbox(s.fetch);
    assert.equal((await sb.commands.run("exit 3")).exitCode, 3);
    const err = await sb.commands.run("exit 3", { check: true }).catch((e: unknown) => e);
    assert.ok(err instanceof CommandExitError);
    assert.equal(err.exitCode, 3);
    assert.match(err.message, /exited 3: boom/);
  });

  it("streams output to callbacks, and keeps it for the result", async () => {
    const s = scripted(
      json(201, execInfo()),
      streamed([record(1, "stdout", "hel"), ": keep-alive\n\n", record(2, "stderr", "warn\n"), record(3, "stdout", "lo\n"), exitEvent(execInfo({ state: "exited", exit_code: 0 }))]),
    );
    const out: string[] = [];
    const err: string[] = [];
    const r = await sandbox(s.fetch).commands.run("x", { onStdout: (t) => out.push(t), onStderr: (t) => err.push(t) });
    assert.equal((s.calls[0]?.json as { wait?: boolean }).wait, undefined);
    assert.equal(s.calls[1]?.url.pathname, `/compute/v1/sandboxes/${sbx}/exec/${exe}/output`);
    assert.equal(s.calls[1]?.headers.get("last-event-id"), null);
    assert.deepEqual(out, ["hel", "lo\n"]);
    assert.deepEqual(err, ["warn\n"]);
    assert.equal(r.stdout, "hello\n");
    assert.equal(r.stderr, "warn\n");
    assert.equal(r.exitCode, 0);
    assert.equal(r.truncated, false);
  });

  it("decodes text split across records", async () => {
    const bytes = new TextEncoder().encode("é");
    const rec = (seq: number, b: Uint8Array) => `id: ${seq}\nevent: stdout\ndata: ${btoa(String.fromCharCode(...b))}\n\n`;
    const s = scripted(json(201, execInfo()), streamed([rec(1, bytes.subarray(0, 1)), rec(2, bytes.subarray(1)), exitEvent(execInfo({ state: "exited", exit_code: 0 }))]));
    const out: string[] = [];
    const r = await sandbox(s.fetch).commands.run("x", { onStdout: (t) => out.push(t) });
    assert.equal(out.join(""), "é");
    assert.equal(r.stdout, "é");
  });

  it("resumes a cut stream after the last record, and says truncated after a gap", async () => {
    const s = scripted(
      json(201, execInfo()),
      streamed([record(1, "stdout", "a")], { cut: true }),
      streamed([`event: gap\ndata: {"after_seq":1,"next_seq":3}\n\n`, record(3, "stdout", "c"), exitEvent(execInfo({ state: "exited", exit_code: 0 }))]),
    );
    const r = await sandbox(s.fetch).commands.run("x", { onStdout: () => undefined });
    assert.equal(s.calls[2]?.headers.get("last-event-id"), "1");
    assert.equal(r.stdout, "ac");
    assert.equal(r.truncated, true);
  });

  it("resumes after an error event that a new stream can mend", async () => {
    const s = scripted(
      json(201, execInfo()),
      streamed([record(1, "stdout", "a"), `event: error\ndata: {"code":"lifecycle_conflict","message":"the sandbox was suspended"}\n\n`]),
      // A record read already, sent again, is not taken twice.
      streamed([record(1, "stdout", "a"), record(2, "stdout", "b"), exitEvent(execInfo({ state: "exited", exit_code: 0 }))]),
    );
    const r = await sandbox(s.fetch).commands.run("x", { onStdout: () => undefined });
    assert.equal(r.stdout, "ab");
    assert.equal(s.calls[2]?.headers.get("last-event-id"), "1");
  });

  it("stops at an error event no new stream can mend", async () => {
    const s = scripted(json(201, execInfo()), streamed([`event: error\ndata: {"code":"unauthenticated","message":"the key was revoked"}\n\n`]));
    const err = await sandbox(s.fetch).commands.run("x", { onStdout: () => undefined }).catch((e: unknown) => e);
    assert.ok(err instanceof ComputeError);
    assert.equal(err.code, "unauthenticated");
    assert.equal(err.status, 401);
    assert.equal(err.detail, "the key was revoked");
  });

  it("stops a stream that keeps failing at once, after its retries", async () => {
    const s = scripted(json(201, execInfo()), streamed([], { cut: true }), streamed([], { cut: true }));
    const err = await sandbox(s.fetch, 1).commands.run("x", { onStdout: () => undefined }).catch((e: unknown) => e);
    assert.ok(err instanceof Error);
    assert.match(err.message, /cut/);
    assert.equal(s.calls.length, 3);
  });

  it("writes input whole, the rest again when the command took part, then closes it", async () => {
    const s = routed({
      "/exec": [json(201, execInfo({ stdin: true }))],
      "/output": [streamed([record(1, "stdout", "done\n"), exitEvent(execInfo({ state: "exited", exit_code: 0 }))])],
      "/input": [
        json(200, { accepted: 3, written: 3, closed: false }),
        json(200, { accepted: 2, written: 5, closed: false }),
        json(200, { accepted: 0, written: 5, closed: true }),
      ],
    });
    const r = await sandbox(s.fetch).commands.run("cat", { stdin: "hello" });
    assert.equal((s.calls[0]?.json as { stdin: boolean }).stdin, true);
    const writes = s.calls.filter((c) => c.url.pathname.endsWith("/input")).map((c) => c.json);
    assert.deepEqual(writes, [{ data: btoa("hello") }, { data: btoa("lo") }, { close: true }]);
    assert.equal(r.stdout, "done\n");
    assert.equal(s.calls.filter((c) => c.url.pathname.endsWith("/signal")).length, 0, "a command whose input was written is never signalled");
  });

  it("ends a command whose input cannot be written, and says why", async () => {
    let killed = false;
    const s = routed({
      "/exec": [json(201, execInfo({ stdin: true }))],
      "/output": [
        async () => {
          // The command ends when it is killed (given up after 5 s, so a failing run ends too).
          for (let i = 0; i < 1000 && !killed; i++) {
            await new Promise((r) => setTimeout(r, 5));
          }
          return killed ? streamed([exitEvent(execInfo({ state: "killed", signal: "KILL" }))]) : streamed([], { cut: true });
        },
      ],
      "/input": [problem(403, "permission_denied", { detail: "the key may not" })],
      "/signal": [
        (call) => {
          killed = (call.json as { signal: string }).signal === "KILL";
          return empty();
        },
      ],
    });
    const err = await sandbox(s.fetch).commands.run("cat", { stdin: "x" }).catch((e: unknown) => e);
    assert.ok(err instanceof ComputeError);
    assert.equal(err.code, "permission_denied");
    assert.equal(killed, true);
  });

  it("stops writing input when the output cannot be read", async () => {
    const stall = () => json(200, { accepted: 0, written: 0, closed: false });
    const s = routed({
      "/exec": [json(201, execInfo({ stdin: true }))],
      "/output": [streamed([`event: error\ndata: {"code":"unauthenticated","message":"the key was revoked"}\n\n`])],
      "/input": Array.from({ length: 50 }, stall),
    });
    const err = await sandbox(s.fetch).commands.run("cat", { stdin: "x" }).catch((e: unknown) => e);
    assert.ok(err instanceof ComputeError && err.code === "unauthenticated");
    const writes = s.calls.filter((c) => c.url.pathname.endsWith("/input")).length;
    await new Promise((r) => setTimeout(r, 500));
    assert.equal(s.calls.filter((c) => c.url.pathname.endsWith("/input")).length, writes, "input written after the read failed");
    assert.equal(s.calls.filter((c) => c.url.pathname.endsWith("/signal")).length, 0);
  });

  it("ignores input refused because the command ended", async () => {
    const s = routed({
      "/exec": [json(201, execInfo({ stdin: true }))],
      "/output": [streamed([exitEvent(execInfo({ state: "exited", exit_code: 0 }))])],
      "/input": [problem(409, "lifecycle_conflict", { detail: "the command has ended" })],
    });
    const r = await sandbox(s.fetch).commands.run("true", { stdin: "unread" });
    assert.equal(r.exitCode, 0);
  });
});

describe("commands.start", () => {
  it("reads events by iteration, and the result after", async () => {
    const s = scripted(
      json(201, execInfo({ tty: true, stdin: true })),
      streamed([record(1, "tty", "$ "), exitEvent(execInfo({ state: "killed", signal: "KILL", exit_code: null }))]),
    );
    const h = await sandbox(s.fetch).commands.start("bash", { tty: { rows: 30, cols: 100 }, stdin: true, timeoutMs: 1500 });
    assert.deepEqual(s.calls[0]?.json, { command: ["/bin/sh", "-c", "bash"], stdin: true, tty: true, tty_size: { rows: 30, cols: 100 }, timeout_seconds: 2 });
    const types: string[] = [];
    for await (const ev of h) {
      types.push(ev.type);
    }
    assert.deepEqual(types, ["stdout", "exit"]);
    const r = await h.wait();
    assert.equal(r.stdout, "$ ");
    assert.equal(r.state, "killed");
    assert.equal(r.signal, "KILL");
    assert.equal(r.exitCode, null);
  });

  it("leaves the stream to wait() when an iteration stops early", async () => {
    const s = scripted(json(201, execInfo()), streamed([record(1, "stdout", "a"), record(2, "stdout", "b"), exitEvent(execInfo({ state: "exited", exit_code: 0 }))]));
    const h = await sandbox(s.fetch).commands.start("x");
    for await (const ev of h) {
      assert.equal(ev.type, "stdout");
      break;
    }
    const r = await h.wait();
    assert.equal(s.calls.length, 2);
    assert.equal(r.stdout, "ab");
    assert.equal(r.truncated, false);
  });

  it("resumes after the last record read once disconnected", async () => {
    const s = scripted(
      json(201, execInfo()),
      streamed([record(1, "stdout", "a"), record(2, "stdout", "b")]),
      streamed([`event: gap\ndata: {"after_seq":1,"next_seq":3}\n\n`, record(3, "stdout", "c"), exitEvent(execInfo({ state: "exited", exit_code: 0 }))]),
    );
    const h = await sandbox(s.fetch).commands.start("x");
    for await (const ev of h) {
      assert.equal(ev.type, "stdout");
      break;
    }
    await h.disconnect();
    const r = await h.wait();
    assert.equal(s.calls[2]?.headers.get("last-event-id"), "1");
    // "b" was on its way when the stream stopped: read once, so missed.
    assert.equal(r.stdout, "ac");
    assert.equal(r.truncated, true);
  });

  it("signals, resizes, and closes input", async () => {
    const s = scripted(json(201, execInfo({ tty: true, stdin: true })), empty(), empty(), json(200, { accepted: 0, written: 0, closed: true }));
    const h = await sandbox(s.fetch).commands.start("bash", { tty: true, stdin: true });
    await h.kill("INT");
    await h.resize(50, 132);
    await h.closeStdin();
    assert.deepEqual(
      s.calls.slice(1).map((c) => [c.url.pathname.split("/").pop(), c.json]),
      [
        ["signal", { signal: "INT" }],
        ["resize", { rows: 50, cols: 132 }],
        ["input", { close: true }],
      ],
    );
    assert.deepEqual((s.calls[0]?.json as { tty_size?: unknown }).tty_size, undefined);
  });

  it("ends a wait under way when disconnected, and a later wait resumes", async () => {
    const s = scripted(
      json(201, execInfo()),
      streamed([record(1, "stdout", "a")], { hang: true }),
      streamed([record(2, "stdout", "b"), exitEvent(execInfo({ state: "exited", exit_code: 0 }))]),
    );
    let h: Awaited<ReturnType<Sandbox["commands"]["start"]>> | undefined;
    h = await sandbox(s.fetch).commands.start("x", { onStdout: (t) => void (t === "a" && h?.disconnect()) });
    await assert.rejects(h.wait(), DisconnectedError);
    const r = await h.wait();
    assert.equal(s.calls[2]?.headers.get("last-event-id"), "1");
    assert.equal(r.stdout, "ab");
  });

  it("ends a read waiting on a quiet stream at once when disconnected", async () => {
    const s = scripted(
      json(201, execInfo()),
      streamed([record(1, "stdout", "a")], { hang: true }),
      streamed([record(2, "stdout", "b"), exitEvent(execInfo({ state: "exited", exit_code: 0 }))]),
    );
    let seen = false;
    const h = await sandbox(s.fetch).commands.start("x", { onStdout: () => (seen = true) });
    const waiting = h.wait();
    while (!seen) {
      await new Promise((r) => setTimeout(r, 5));
    }
    await new Promise((r) => setTimeout(r, 20)); // the read now waits on a stream that sends nothing more
    await h.disconnect();
    await assert.rejects(waiting, DisconnectedError);
    assert.equal((await h.wait()).stdout, "ab");
  });

  it("lets go of a stream no read waits on when disconnected, even if fetch ignores the abort", async () => {
    let cancelled = false;
    const answers = [
      json(201, execInfo()),
      streamed([record(1, "stdout", "a"), record(2, "stdout", "b")], { hang: true, onCancel: () => (cancelled = true) }),
    ];
    // A fetch of the caller's own, whose bodies go on whatever the signal says.
    const fetch = (async () => answers.shift() as Response) as typeof globalThis.fetch;
    const transport = new Transport({ apiKey: "ck_test", baseUrl: "https://api.test/compute/v1", fetch });
    const h = await new Sandbox({ api: new Api(transport), transport }, sandboxInfo as SandboxInfo).commands.start("x");
    for await (const ev of h) {
      assert.equal(ev.type, "stdout");
      break;
    }
    await h.disconnect();
    await new Promise((r) => setTimeout(r, 20));
    assert.equal(cancelled, true);
  });

  it("ends a wait disconnected before its read began", async () => {
    const s = scripted(json(201, execInfo()), streamed([exitEvent(execInfo({ state: "exited", exit_code: 0 }))]));
    const h = await sandbox(s.fetch).commands.start("x");
    const waiting = h.wait();
    await h.disconnect();
    await assert.rejects(waiting, DisconnectedError);
    assert.equal((await h.wait()).exitCode, 0);
  });

  it("lets go of the stream once the command has ended", async () => {
    let cancelled = false;
    const s = scripted(json(201, execInfo()), streamed([exitEvent(execInfo({ state: "exited", exit_code: 0 }))], { hang: true, onCancel: () => (cancelled = true) }));
    const h = await sandbox(s.fetch).commands.start("x");
    await h.wait();
    assert.equal(cancelled, true);
  });

  it("waits again after a wait that failed, after the last record read", async () => {
    const s = scripted(
      json(201, execInfo()),
      // A cut after output resumes at once; one with none, with no retries left, fails the wait.
      streamed([record(1, "stdout", "a")], { cut: true }),
      streamed([], { cut: true }),
      streamed([record(2, "stdout", "b"), exitEvent(execInfo({ state: "exited", exit_code: 0 }))]),
    );
    const h = await sandbox(s.fetch, 0).commands.start("x");
    await assert.rejects(h.wait(), /cut/);
    const r = await h.wait();
    assert.deepEqual(s.calls.slice(1).map((c) => c.headers.get("last-event-id")), [null, "1", "1"]);
    assert.equal(r.stdout, "ab");
  });

  it("connects to a command already started", async () => {
    const s = scripted(json(200, execInfo()), streamed([exitEvent(execInfo({ state: "exited", exit_code: 0 }))]));
    const h = await sandbox(s.fetch).commands.connect(exe);
    assert.equal(h.id, exe);
    assert.equal((await h.wait()).exitCode, 0);
  });
});
