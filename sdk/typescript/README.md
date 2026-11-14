# @impulsehosting/compute

The TypeScript SDK for ImpulseCompute: sandboxes (each a microVM of its own), the commands they run, their files and
the ports they expose. For Node 20 and later, Deno and Bun, with no runtime dependencies.

```sh
npm install @impulsehosting/compute
```

## Quickstart

```ts
import { Compute } from "@impulsehosting/compute";

const compute = new Compute(); // the key from COMPUTE_API_KEY

const sbx = await compute.sandboxes.create({ template: "node", ttl: "30m" });
try {
  const r = await sbx.commands.run("node -e 'console.log(6 * 7)'");
  console.log(r.stdout); // 42

  // A path is absolute, or relative to the user's home (where commands run by default).
  await sbx.files.write("hello.txt", "hi\n");
  console.log(await sbx.files.readText("hello.txt")); // hi
} finally {
  await sbx.destroy();
}
```

A sandbox made without a firewall policy reaches no network at all: make it with one that allows what it needs
(`firewallPolicy`).

## The client

`new Compute(options)` takes:

- `apiKey`: the API key, else `COMPUTE_API_KEY`;
- `baseUrl`: the API's address, else `COMPUTE_API_URL`, else `https://api.impulse.host/compute/v1` (Impulse Hosting's,
  which opens with its beta; a hosting provider running ImpulseCompute has an address of its own);
- `timeoutMs`: how long a call waits for its answer (60 s by default);
- `maxRetries`: how many times a call that failed for a passing reason is tried again (2 by default);
- `fetch`, `headers`: a `fetch` of your own, and headers for every call.

Calls are retried when no answer came (a connection refused or reset, a timeout), on `429`, `502`, `503` and `504`
unless the API marks the error not retryable (a quota reached is not), and on any error it marks retryable. A retry
waits 0.5 s doubling (with jitter, up to 8 s), or as long as `Retry-After` says when that is a minute or less; a longer
wait is left to you, the error's `retryAfter` saying how long. Every call that changes something carries an `Idempotency-Key`, the same on each of its retries,
so a retry never applies a change twice; pass `idempotencyKey` where a helper takes one to make a change once across
your own retries too.

## Sandboxes

```ts
const sbx = await compute.sandboxes.create({
  template: "base", // or node, deno, or a template of yours
  name: "build-42",
  ttl: "1h",
  idleSuspend: "10m", // null never suspends it
  vcpu: 2,
  memoryMb: 2048,
  env: { NODE_ENV: "production" },
  secrets: ["DATABASE_URL"],
  firewallPolicy: "open",
  labels: { team: "data" },
});

const again = await compute.sandboxes.get("build-42");
for await (const s of compute.sandboxes.list({ label: "team=data" })) {
  console.log(s.id, s.state, s.expiresAt);
}

await sbx.suspend(); // memory and disk saved, memory released
await sbx.resume();
await sbx.extend("2h");
await sbx.destroy();
```

## Commands

```ts
// One call that waits: a string runs under /bin/sh -c, an array as it is.
const r = await sbx.commands.run(["python3", "-c", "print('hi')"], { cwd: "/srv", timeoutMs: 60_000 });
r.exitCode; r.stdout; r.stderr; r.truncated;

// Output as it arrives, and input.
await sbx.commands.run("npm test", { onStdout: (t) => process.stdout.write(t), onStderr: (t) => process.stderr.write(t) });
await sbx.commands.run("wc -c", { stdin: "hello" });

// A non-zero exit is the result's to say; check makes it a CommandExitError.
await sbx.commands.run("make", { check: true });

// Started, then written to and read as it runs.
const sh = await sbx.commands.start("bash", { stdin: true, tty: { rows: 40, cols: 120 } });
await sh.sendStdin("ls\nexit\n");
for await (const ev of sh) {
  if (ev.type === "stdout") process.stdout.write(ev.data);
}
const result = await sh.wait();

// One that runs on until it is signalled.
const server = await sbx.commands.start("npm start", { onStdout: (t) => process.stdout.write(t) });
await server.kill("INT");
await server.wait();
```

A command's output is read once. A stream cut short (a connection lost, the sandbox suspended) is resumed after the
last record read; output missed meanwhile makes the result `truncated`. A result keeps up to 1 MiB of each stream;
the callbacks and the events see all of it. Reading a command's output resumes its sandbox if it was suspended, as any
call that reaches the sandbox does; `disconnect()` stops reading (the command runs on), and a later read resumes.

## Files

```ts
await sbx.files.write("/srv/data.json", JSON.stringify(data)); // text, bytes, a Blob or a stream
const bytes = await sbx.files.read("/srv/out.bin");
const text = await sbx.files.readText("/srv/out.txt");
const stream = await sbx.files.readStream("/var/log/app.log");

const listing = await sbx.files.list("/srv"); // entries, sorted by name
const info = await sbx.files.stat("/srv/data.json");
await sbx.files.exists("/srv/missing"); // false
await sbx.files.mkdir("/srv/a/b"); // its missing parents too
await sbx.files.rename("/srv/a", "/srv/c");
await sbx.files.remove("/srv/c", { recursive: true });
```

A file is written whole: a reader never sees half of it. Text and bytes carry their SHA-256, so the sandbox refuses a
body changed on the way. An upload takes as long as it takes unless `timeoutMs` bounds it. A refusal by the sandbox (a path not found, permission denied) is a `ComputeError` whose
`pathReason()` says why.

## Ports

```ts
const app = await sbx.commands.start("node server.js"); // listening on 8080
const preview = await sbx.ports.expose(8080); // token-gated
// The app may take a moment to listen: until it does, the preview answers an error.
const res = await fetch(preview.url, { headers: preview.headers() }); // Impulse-Preview-Token
const open = await sbx.ports.expose(3000, { public: true }); // anyone with the URL: for a browser or an iframe
const rotated = await sbx.ports.rotateToken(8080, { tokenTtl: "1h" });
await sbx.ports.unexpose(8080);
```

A private port's access token is in the answer that minted it only. When that answer is lost and a retry is told the
token was already issued, the SDK rotates the token and returns the new one.

## Templates and operations

```ts
const tpl = await compute.templates.build({ name: "py-data", image: "python:3.12-slim" });
const sbx = await compute.sandboxes.create({ template: "py-data" });

// A call that starts work returns an Operation; wait for it.
const op = await compute.api.restartService("api");
await compute.operations.wait(op); // OperationFailedError, OperationTimeoutError
```

## Cloaked secrets

A secret set with a `cloak` reaches your sandboxes and services as a placeholder. The egress proxy outside the VM
puts the value in the named request headers (`Authorization` unless you say otherwise) of HTTPS requests to the hosts
you named, and nowhere else.

```ts
await compute.api.setEnvVar("OPENAI_API_KEY", {}, { value: "sk-...", secret: true, cloak: { hosts: ["api.openai.com"] } });
const sbx = await compute.sandboxes.create({ template: "node", secrets: ["OPENAI_API_KEY"], firewallPolicy: "open" });
// In the sandbox, OPENAI_API_KEY is impulse_cloaked_...; a request to api.openai.com carries the key.
```

The workload trusts the proxy through a certificate authority given to it at its start (`NODE_EXTRA_CA_CERTS`,
`DENO_CERT`, `SSL_CERT_FILE` and the like are set for you). A value a host echoes in a response (as it was sent, as JSON
writes it, or percent-encoded) is turned back into the placeholder; one echoed in another form (base64, a part of it)
would still show the workload the value: name only the hosts the secret is for, and cloak a random key.

## Scoped sandboxes

A sandbox can be granted a prefix of one of your per-workload storage bindings, read-only unless you ask for
`read_write` (the API key needs `compute:manage` as well as `compute:sandbox`), and can act as one of your Impulse
Auth users with the access token your Auth service issued that user. It holds no standing key: the AWS SDKs inside it
fetch short-lived keys from the machine that runs it, and it reads the token at `IMPULSE_ACT_AS_TOKEN_URI`.

```ts
const sbx = await compute.sandboxes.create({
  template: "node",
  ttl: "1h", // at least as long as the token lasts
  grant: { binding: "agent-data", prefix: "runs/42/" },
  actAs: { authBinding: "users", userAccessToken },
});
sbx.grant; // { binding, prefix, access, generation }
sbx.actAs; // { auth_binding, user_id, expires_at }, never the token
await sbx.replaceActAs(freshToken); // the same user, before the token ends
await sbx.dropActAs();
```

The token is the user's whole credential while it lasts: anything in the sandbox can read it. Require
reauthentication for password changes in every project whose tokens you hand to a sandbox.

## Everything else

`compute.api` has one method per operation of the API, with its types, for what the helpers do not cover: services,
deployments, environment variables, firewall policies and logs.

## Errors

- `ComputeError`: the API answered with an error. It has the `status`, the `code` (`resource_not_found`,
  `quota_exceeded`, …), the `detail`, the `requestId` to quote to support, and the rest of the problem.
- `ComputeConnectionError`: no answer, after the call's retries.
- `OperationFailedError`, `OperationTimeoutError`, `CommandExitError` and `DisconnectedError`.

All of them are `ImpulseComputeError`s.

## Licence

MIT.
